# 星船岸漂流浮标遥测权威时间线重建器

## 项目目标

构建一个纯离线 Go CLI，对卫星、救援船和岸站中继的漂流浮标 JSONL 遥测进行校验、外部排序、去重、冲突裁决、循环序号展开和设备时钟校正，并产生标准时间线、汇总报告及可持久查询的决策证据。项目使用有界流水线、磁盘分区和可校验阶段清单处理百万级记录；崩溃后可从已完成阶段恢复。规划为 7 个有实际职责的 Go 包、26 个生产 Go 文件及约 2450—2650 行有效生产代码，严格控制在 2000—3000 行内；不包含网络接收、数据库、地图、硬件控制或原始证据删除功能。

## 端到端业务流程

1. validate：读取并校验配置与全部日志，逐行生成含文件名、从 1 开始的行号、问题码、严重度和说明的规范 JSONL；损坏行、未知浮标、非法来源、字段缺失、越界序号和非法时间作为可审计问题记录并跳过，配置不可解析、日志不可读或最终无可用记录则终止。
2. rebuild 的摄取阶段：按规范路径排序输入文件，多个文件可并发解析；记录经规范化后写入按浮标与会话键分区的磁盘块。内存令牌限制块大小和通道容量，块内排序后执行限制打开文件数的多轮归并，因此输入参数顺序、工作线程数和块边界不会影响结果。
3. rebuild 的决策阶段：先折叠完全重复记录，再按会话展开循环序号；每个逻辑序号收集候选记录、识别内容冲突，并用固定比较元组选出暂定主记录。随后识别缺口、异常跳号和迟到记录，所有候选、胜负理由及异常标记写入决策账本。
4. rebuild 的时间阶段：从获选的时间同步事件建立时钟锚点，对锚点间偏移做确定性线性插值，对允许距离内的单边锚点做常量偏移外推；输出校正时间、可信度及缺锚点、锚点间隔过大或漂移超限标记。时间校正不反向改变已经完成的冲突主记录选择。
5. 发布阶段：先在临时位置完成时间线 JSONL、规范报告 JSON 和证据目录，校验计数与摘要后原子改名发布。报告按浮标及全局统计各中继来源的有效输入量和主记录贡献量，以及重复、冲突、缺口、跳号、迟到和各时间可信度数量。
6. explain：从 rebuild 生成的只读证据目录按浮标、会话和逻辑序号查询；也可按原始循环序号返回其全部回绕实例。结果按固定键排序，展示候选指纹、规范化内容、来源、重复出处、比较元组、获选原因、冲突差异、序号展开过程和时钟计算过程。

## 核心组件与职责

1. 命令与运行协调组件（cmd/starshipbuoy、internal/app，5 个生产文件，约 390 行）：实现 validate、rebuild、explain 的参数契约、退出码、上下文取消、有界工作队列、确定性错误归并、阶段调度和恢复入口。
2. 浮标配置组件（internal/config，3 个生产文件，约 260 行）：解析带版本的配置 JSON，定义每个浮标的序号模数、最大前跳、乱序窗口、允许漂移、锚点距离与间隔、同步不确定度上限，并验证三类中继来源优先级是无重复的完整排列。
3. 日志摄取组件（internal/ingest，4 个生产文件，约 410 行）：流式读取 JSONL，保留文件与行号，严格校验字段和时间，规范化 JSON 载荷、UTC 时间及路径，计算内容和完整记录指纹，并生成稳定排序的问题对象。
4. 外部排序与恢复组件（internal/spool，4 个生产文件，约 470 行）：按浮标和会话分区，创建排序块并执行有界多路归并；维护包含配置摘要、排序后输入清单、参数、阶段状态和产物校验和的持久清单，支持崩溃恢复及损坏阶段重算。
5. 权威时间线重建组件（internal/rebuild，6 个生产文件，约 650 行）：完成完全重复折叠、循环序号展开、候选分组、冲突裁决、缺口与迟到分析、同步锚点计算、漂移分段、可信度分级和最终时间线组装。
6. 证据与输出组件（internal/evidence，4 个生产文件，约 370 行）：写入分桶决策账本和稀疏查询索引，生成汇总报告，实现 explain 查询，并用固定字段顺序、固定换行和原子发布保证逐字节稳定输出。

## 领域规则与不变量

1. 配置顶层包含 schema_version、relay_priority 和 buoys；每个浮标 ID 唯一，配置 sequence_modulus、max_forward_jump、reorder_window、allowed_drift_ppm、max_anchor_distance、max_anchor_gap、max_sync_uncertainty_ns。relay_priority 必须恰好包含 satellite、rescue_vessel、shore_station，排名越小优先级越高。
2. 日志记录必须包含 buoy_id、session_id、sequence、device_time、received_time、relay_source、event_type 和 payload。浮标与会话 ID 必须为受限长度的非空 UTF-8 字符串；sequence 必须处于该浮标的 [0, sequence_modulus)；中继来源只能是配置中的三类来源。
3. 所有输入时间必须是带时区的严格 RFC3339Nano；内部转换为 UTC 纳秒。输出一律使用 UTC RFC3339Nano 的 Z 表示。载荷采用确定性规范 JSON：对象键按 UTF-8 字节升序、数组保持顺序、字符串统一转义、数字去除无意义的正号和尾零且负零归一为零。
4. 完全重复指规范化后八个业务字段全部相同的记录；仅保留一个候选并累计额外出现次数，出处按规范文件名和行号排序。相同浮标、会话及逻辑序号下，event_type 或规范载荷不同即为冲突；载荷相同但接收时间或来源不同属于佐证重传而非完全重复。
5. 每个会话按 received_time、来源优先级、device_time、原始序号、event_type、载荷摘要和完整摘要升序处理。首次原始序号直接成为逻辑序号；之后在 q+k×模数的非负候选中选择距离当前高水位最近者，距离相同选择较小者。选中值高于高水位时推进，高于 1 形成缺口，高于 max_forward_jump 同时标记异常跳号；选中值落后高水位超过 reorder_window 时标记迟到。正常从模数末端到零且逻辑差为 1 只计为回绕，不计缺口。
6. 同一逻辑序号的暂定主记录采用固定最小比较元组：received_time、来源优先级、device_time、event_type UTF-8 字节、规范载荷摘要、完整记录摘要。决策账本保存每一层比较结果；时钟校正、输入文件次序、并发完成次序及出处路径均不得改变主记录。
7. time_sync 事件的载荷必须含 reference_time 和 uncertainty_ns。有效锚点偏移为 reference_time-device_time；不确定度超过配置上限、参考时间非法或设备时间不递增的锚点不可用于校时并产生审计问题。发生同步载荷冲突时仍使用已裁决主记录，但相应时间区段最多为低可信度。
8. 两个有效锚点之间按设备时间对偏移做纳秒整数线性插值，除法余数向零截断；区段漂移率为偏移变化量除以设备时间跨度的百万分比。漂移率超限时仍输出可复算的插值时间，但区段标记 drift_exceeded 且为低可信度；锚点跨度超过 max_anchor_gap 同样降为低可信度。
9. 只有一侧锚点且设备时间距离不超过 max_anchor_distance 时应用该锚点的常量偏移，标为 medium 和 extrapolated。找不到距离内的有效锚点时 corrected_time 为 null，标为 untrusted 和 no_valid_anchor。被两个合格锚点包围、跨度与漂移均合格且无同步冲突时为 high。
10. 浮标与启动会话是强隔离边界：序号高水位、重复集合、冲突组、同步锚点、缺口和可信度不得跨边界共享。最终时间线固定按 buoy_id、session_id、logical_sequence 排序，不推断不同会话之间的时间连续性。
11. 时间线和问题输出均为 UTF-8、每对象一行、LF 结尾；字段顺序固定，标记按预定义枚举顺序排列。报告对象键和所有明细数组使用固定顺序，不写入运行时间、随机 ID 或绝对工作目录；run_id 由配置和排序后输入内容摘要导出。
12. 重复参数中的同一路径只摄取一次并生成 duplicate_input_argument 问题；不同路径中内容相同的记录仍按跨文件重复处理。输入路径列表先规范化排序，解释中的出处也排序，因此仅改变日志参数顺序时所有成功产物逐字节相同。
13. 退出码 0 表示命令完成且没有审计异常；1 表示仍成功产生可用结果但发现损坏行、重复、冲突、缺口、异常跳号、迟到、校时异常或 explain 无匹配；2 表示参数或配置无效、文件不可读、工作清单不可恢复、磁盘写入失败或没有任何可用记录。

## 数据模型与持久化

1. BuoyConfig：浮标 ID、序号模数、最大前跳、乱序窗口、允许漂移率、最大锚点距离、最大锚点间隔和同步不确定度上限；ConfigSet 另保存模式版本及中继优先级。
2. InputRecord：八个原始业务字段及解析后的 UTC 纳秒；RecordEnvelope 增加规范文件名、行号、规范载荷、内容摘要和完整记录摘要。
3. Issue：稳定问题码、severity、file、line、buoy_id、session_id、sequence、message 和 detail；问题按 file、line、code、记录摘要排序。文件级 I/O 错误使用 line=0，记录与配置字段错误使用真实的从 1 开始的行号。
4. CandidateGroup：浮标、会话、原始序号、逻辑序号、规范候选列表、重复出处、内容摘要集合、冲突状态、比较元组和获选候选。
5. ClockAnchor 与 ClockSegment：同步序号、设备时间、参考 UTC、偏移、不确定度、左右锚点、插值或外推方法、漂移率、有效性原因和可信度。
6. TimelineEntry：buoy_id、session_id、logical_sequence、raw_sequence、主记录业务字段、corrected_time、time_confidence、按固定顺序排列的 flags、duplicate_count、candidate_count 和 decision_id。
7. DecisionLedgerEntry：decision_id、全部候选与出处、折叠依据、序号展开候选、主记录逐层裁决、缺口或迟到判断、所用锚点、时间公式及最终标记；按摘要分桶并由稀疏索引定位。
8. SummaryReport：内容导出的 run_id、输入和有效记录数、按来源的接收量与主记录贡献量、重复额外数、冲突序号数、回绕数、迟到数、异常跳号、缺口闭区间列表，以及 high、medium、low、untrusted 的时间条目数。
9. RunManifest：格式与算法版本、配置 SHA-256、按规范路径排序的输入大小和 SHA-256、影响结果的参数、阶段状态、块与账本产物清单、校验和及已发布输出摘要。

## 公开接口

1. starshipbuoy validate --config <config.json> [--work-dir <dir>] [--memory-mib <n>] [--workers <n>] [--max-line-bytes <n>] <logs...>：将稳定排序的 Issue JSONL 写到标准输出；不修改日志。
2. starshipbuoy rebuild --config <config.json> --timeline <timeline.jsonl> --report <report.json> --evidence-dir <dir> --work-dir <dir> [--memory-mib <n>] [--workers <n>] [--max-open-files <n>] <logs...>：生成权威时间线、报告和 explain 证据。相同清单默认恢复；输入或结果参数不匹配时拒绝复用，并要求选择新的工作目录。
3. starshipbuoy explain --evidence-dir <dir> --buoy <id> --sequence <logical> [--session <id>]：按逻辑序号查询；未指定会话时返回该浮标下所有匹配会话并固定排序。
4. starshipbuoy explain --evidence-dir <dir> --buoy <id> --raw-sequence <raw> [--session <id>]：查询循环原始序号的所有回绕实例。explain 输出规范 JSONL，证据目录版本或摘要不匹配时以退出码 2 拒绝查询。
5. 仓库包含 go.mod、Dockerfile 和最小运行说明；Dockerfile 使用 TARGETOS/TARGETARCH 构建静态二进制，可由 buildx 同时生成 linux/amd64 与 linux/arm64 镜像。运行时不监听端口、不访问网络，仅挂载只读输入和可写输出目录。

## 失败边界

1. 单条日志损坏、字段非法、未知浮标、非法同步载荷属于记录级审计异常：保留精确文件与行号，跳过该记录，继续处理其他浮标和会话；任何失败记录都不得部分进入排序块。
2. 配置语法或约束错误、日志打开或中途读取失败、没有有效记录属于输入不可处理：退出码 2，最终时间线、报告和证据目录均不发布。配置错误定位到配置文件及字段所在行。
3. 工作线程错误不按最先到达者决定结果；协调器收集错误并按阶段、文件、行号和错误码排序。致命错误触发上下文取消、关闭生产者并等待消费者退出，避免 goroutine 泄漏和半写块。
4. 排序块、清单和证据分桶均带版本、记录数与 SHA-256。恢复时校验已完成阶段；单个生成块损坏且上游仍完整时确定性重算该阶段，清单本身损坏或源输入摘要改变时拒绝恢复。
5. 磁盘空间不足、权限错误或原子改名失败只留下带 run_id 的未发布临时产物并退出码 2；不会覆盖已存在且摘要不同的正式输出，也不会删除任何原始 JSONL。
6. memory-mib 通过共享令牌约束解析缓冲、排序块和归并堆；超长行超过 max-line-bytes 时作为带行号的审计问题跳过。归并使用 max-open-files 限制扇入，避免百万级输入导致内存或文件描述符无界增长。
7. 单个浮标或会话的冲突、缺口或校时失败只降低该隔离分区的结果与退出状态，不阻塞其他分区生成；报告明确区分可用但不可信的时间和完全没有校正时间的记录。

## 验收标准

1. 仓库包含 go.mod、Dockerfile、7 个有职责的 Go 包和至少 26 个生产 Go 文件；有效生产 Go 代码保持在 2000—3000 行、目标约 2500 行，无生成填充、空壳包或未使用声明，并能构建 linux/amd64 与 linux/arm64 镜像。
2. validate 能定位配置及 JSONL 的文件名和行号，继续报告可恢复的损坏行，并严格以 0、1、2 区分干净成功、已完成但有审计异常、不可处理输入；所有问题输出顺序稳定。
3. rebuild 能跨文件折叠完全重复记录、识别冲突重传并按书面比较元组裁决；将同一日志集合的参数顺序、worker 数和内存块大小改变后，时间线、报告及决策账本摘要必须逐字节相同。
4. 循环序号能够确定性展开；正常回绕不产生缺口，普通缺口输出精确闭区间，超出最大前跳同时标记异常跳号，超过乱序窗口的旧记录标记迟到，且 explain 能复述对应计算。
5. 时间同步能够产生可复算的 UTC RFC3339Nano 校正时间；缺失有效锚点时输出 null 与 untrusted，单边外推为 medium，合格双锚点为 high，漂移超限或锚点跨度过大时整段为 low 并进入报告。
6. 在公开的百万条合成记录测试中，进程峰值受 memory-mib 约束且不会保存全量记录于内存；在块生成、归并和证据写入三个阶段分别模拟中断后，使用相同工作目录能够恢复并得到与一次完成相同的产物。
7. 多浮标、多会话混合输入不得共享序号、冲突或时钟状态；报告提供每个来源的接收量和获选贡献量、重复数、冲突数、缺口范围及可信度分布，explain 可按浮标与逻辑或原始序号检索完整决策。
8. 公开测试至少分布于 5 个测试文件并包含不少于 16 个确定性用例，明确覆盖完全正常、跨文件重复、冲突重传、循环序号回绕、同步点缺失、漂移超限、损坏行和多浮标混合八类必测场景；所有测试仅使用固定时间、固定夹具和临时目录。

## 确定性测试场景

1. internal/ingest/decoder_test.go：正常记录解析与 UTC RFC3339Nano 归一化。
2. internal/ingest/decoder_test.go：损坏 JSON 行仍报告文件名和准确行号，后续行继续处理。
3. internal/ingest/decoder_test.go：非法时间、未知中继来源、序号越界分别产生稳定问题码。
4. internal/ingest/decoder_test.go：对象键序不同及等价数字形式得到相同规范载荷摘要。
5. internal/rebuild/conflict_test.go：跨两个文件的完全重复记录折叠，duplicate_count 与排序后出处正确。
6. internal/rebuild/conflict_test.go：相同会话和序号的不同载荷构成冲突，较早接收记录获选。
7. internal/rebuild/conflict_test.go：接收时间相同时按来源优先级、设备时间和摘要完成平局裁决。
8. internal/rebuild/sequence_test.go：连续序号生成无异常时间线。
9. internal/rebuild/sequence_test.go：模数末端到零展开为连续逻辑序号并记录正常回绕。
10. internal/rebuild/sequence_test.go：缺口和超过 max_forward_jump 的异常跳号得到正确闭区间与标记。
11. internal/rebuild/sequence_test.go：超过 reorder_window 后到达的旧序号被标记迟到且不回退高水位。
12. internal/rebuild/clock_test.go：双同步点线性插值产生固定纳秒和 high 可信度。
13. internal/rebuild/clock_test.go：完全缺失同步点时 corrected_time 为 null 且报告 untrusted。
14. internal/rebuild/clock_test.go：计算漂移超过 allowed_drift_ppm 时整个锚点区段为 low。
15. internal/rebuild/clock_test.go：单边锚点在距离内外分别产生 medium 外推与 no_valid_anchor。
16. internal/app/integration_test.go：卫星、救援船和岸站混合的多浮标日志保持状态隔离。
17. internal/app/integration_test.go：反转文件参数顺序、改变 worker 数和强制小排序块后所有产物字节一致。
18. internal/app/integration_test.go：记录级异常、无匹配 explain 和不可读输入分别验证退出码 1、1、2。
19. internal/app/integration_test.go：归并阶段中断后依据清单恢复，结果与全新构建摘要一致。
20. internal/app/integration_test.go：以生成器输入百万条记录，验证有界块数量、有限归并扇入和内存预算统计。

## 组件追踪关系

1. validate 与错误定位由 internal/config 的行号映射、internal/ingest 的逐行解码和 internal/app 的退出策略共同实现，对应 decoder_test.go 与 integration_test.go。
2. 跨文件去重、稳定排序和参数顺序无关性由 internal/ingest 的规范摘要及 internal/spool 的块归并实现，对应 conflict_test.go 和 integration_test.go。
3. 循环序号、缺口、跳号与迟到规则集中在 internal/rebuild/sequence.go，并由 sequence_test.go 的四类状态转换直接覆盖。
4. 冲突裁决集中在 internal/rebuild/dedup.go 与 conflict.go，所有比较层写入 internal/evidence/ledger.go，对应 conflict_test.go 和 explain 集成断言。
5. 同步锚点、插值、外推、漂移和可信度集中在 internal/rebuild/clock.go，并由 clock_test.go 覆盖正常、缺失、超限和距离边界。
6. 恢复、隔离和原子发布由 internal/spool/manifest.go、internal/app/recovery.go 及 internal/evidence/publish.go 协作实现，对应 integration_test.go 的多浮标、中断恢复和逐字节一致性用例。

## 独特性

该计划聚焦漂流浮标在卫星、救援船与岸站多路径中继条件下的离线证据合并，将循环序号展开、冲突裁决、分段校时和逐条可解释账本组成单一权威时间线工作流，核心价值是可复算的遥测取证而非实时监控或任务编排。
