# Graem 功能全景与 tdesktop 对齐计划

本文基于对 `tdesktop/Telegram/SourceFiles` 的重新盘点（`api/`、`boxes/`、`chat_helpers/`、`calls/`、`data/`、`dialogs/`、`editor/`、`export/`、`history/`、`info/`、`inline_bots/`、`main/`、`media/`、`overview/`、`passport/`、`payments/`、`profile/`、`settings/`、`storage/`、`ui/` 等目录），对照 Graem 当前代码整理。

状态图例：

- ✅ 已实现（含主要交互）
- 🟡 部分实现 / 简化版 / 边缘场景缺失
- ❌ 未实现
- ⏸ 用户明确暂缓（后续再排期，不进入当前迭代）
- ➕ Graem 与 tdesktop 的等价实现或额外能力（不依赖其源码/资源）

---

## 1. 账号、登录与多账号

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 手机号 + 验证码登录 | ✅ | ✅ | SMS/App/Email 验证码、重发倒计时 |
| QR 登录 | ✅ | ✅ | 刷新/过期/2FA 回退 |
| 两步验证密码 | ✅ | ✅ | 设置/修改/验证；SRP |
| 注册 / TOS | ✅ | ✅ | 名字/姓氏 |
| 登录验证邮件 | ✅ | ✅ | email code 提示与验证码输入 |
| 多账号切换 / 添加账号 | ✅ | 🟡 | 账号列表/切换/添加；设置会话密码时禁止切换 |
| 会话持久化 / 记住登录 | ✅ | ✅ | session 文件，0600；支持 passcode 加密 |
| 会话锁定 / 本地 passcode | ✅ | ✅ | 解锁、设置/移除 passcode；无自动锁定计时 |
| 账号注销 / 切换后恢复 | ✅ | ✅ | logout 清理会话与账号索引 |
| Passkey 列表 / 删除 | ✅ | ✅ | `account.getPasskeys` / `deletePasskey` |
| Passkey WebAuthn 注册 / 登录 | ✅ | ⏸ | 未接入浏览器/平台 WebAuthn 与认证桥 |
| 恢复邮箱 / 登录邮箱状态 | ✅ | ✅ | 二步验证对话框展示已配置/待验证 pattern |
| 恢复邮箱修改与验证码确认 | ✅ | ⏸ | 未实现走完 `updatePasswordSettings` + 验证码流程 |
| trusted-peer / 完整离线缓存 | ✅ | ⏸ | 仅支付相关可信 peer 未镜像 |
| API 凭据 env/config 读取 | tdesktop 内置官方配置 | ➕ | Graem 只读取用户自己的 `api_id/hash`，缺失显示配置指引 |

## 2. 主窗口、导航与聊天列表

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 侧栏 + 聊天区 + 信息面板三栏/窄屏单栏 | ✅ | ✅ | 窄屏切换、可调侧栏/信息面板 |
| 会话内跳转返回 | ✅ | ✅ | 通过链接/资料/成员/评论等打开其他会话时压栈，标题栏返回按钮返回上一个会话，链式返回；无历史时窄屏返回聊天列表 |
| 聊天列表行：头像/标题/预览/时间/未读/置顶/静音/在线点 | ✅ | ✅ | 固定 62 DIP 虚拟列表 |
| 聊天列表本地搜索 | ✅ | ✅ | 标题/用户名过滤 |
| Archive 归档 | ✅ | ✅ | 归档/取消归档 |
| 自定义文件夹 / 标签 / 颜色 | ✅ | ✅ | 创建/重命名/删除、颜色、拖拽排序、左右移动；右键可管理文件夹分享链接（导出/复制/列表/删除，需文件夹含指定会话）；`t.me/addlist/<slug>` 与 `tg://addlist` 链接可预览文件夹并加入 |
| 文件夹高级过滤规则（未读/类型/排除等） | ✅ | 🟡 | 目前以成员/分组范围为主，规则维度少于 tdesktop |
| 功能文件夹/Folder tabs 远程加载 | ✅ | ✅ | 懒加载 + 缓存 |
| 聊天列表右键菜单 | ✅ | ✅ | 置顶、静音、已读/未读、清空、删除、分组 |
| 聊天列表多选 | ✅ | ✅ | 会话右键进入多选，支持批量已读、静音、归档/取消归档、删除 |
| News/频道信息流（Feed） | ✅ | ❌ | `api_news_*`、`main/` 等未实现 |
| 推荐/相似频道/社区发现 | ✅ | ❌ | `info/similar_peers`、社区发现未做 |
| 隐藏频道 / 兴趣管理 | ✅ | ❌ | `settings_news*` 未做 |

## 3. 聊天视图与消息渲染

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 文本、日期分割、未读分割、消息分组（15 分钟） | ✅ | ✅ | 粘性日期 pill、未读行 |
| 入站/出站气泡、圆角、尖角 tail、主题配色 | ✅ | ✅ | 对齐 tdesktop 430 DIP 与 palette；群组消息头像与发送者名称、via bot 可点击打开对应资料/会话 |
| 文本实体：粗体/斜体/下划线/删除线/代码/预格式/引用/链接/提及/标签/邮箱/电话/自定义 emoji | ✅ | ✅ | 含 UTF-16 entity 转换；自动 URL/文本链接/mailto/tel 可点击并统一处理站外链接、t.me/tg:// 内部链接、邀请链接、贴纸包与代理链接、tg://user/openmessage；@username/mentionName 打开用户，#hashtag 打开搜索；spoiler 下链接先揭示再操作 |
| 文本 spoiler 点击揭示 / 动画遮罩 | ✅ | ✅ | 点击 spoiler 文本块揭示整条消息的 spoiler 实体；无逐段动画 |
| 消息回复头 / 点击跳转回复 | ✅ | ✅ | 含原消息不存在回退与按需加载定位（goToReply） |
| 转发头 / via bot / post author | ✅ | 🟡 | 转发来源、作者、via bot 显示；转发来源名称可点击跳转到原会话/原频道帖子（含 Saved Messages 来源），via bot 可点击打开 Bot；转发对话框支持单选直转发、多选目标批量转发，以及隐藏发送者/隐藏说明文字/静默发送选项；来源列表仍简化 |
| 编辑标记 / 已编辑时间 | ✅ | ✅ | 菜单编辑与 footer 标记 |
| 已发送/已读/发送中/失败状态 | ✅ | ✅ | 单勾/双勾/时钟/失败，失败消息菜单可重试重发并保留 entities |
| 查看次数 / 转发次数 | ✅ | ✅ | footer 显示眼睛/转发图标与紧凑数字（1.2K/1.1M） |
| 置顶消息 / 置顶栏 / 跳转 | ✅ | ✅ | 消息 pin、聊天置顶、pinned bar；置顶栏菜单打开置顶消息列表，支持跳转与取消置顶 |
| TTL 自动删除计时徽标 | ✅ | 🟡 | `TTLPeriod > 0` footer 图标与动态倒计时（随 tick 刷新）；过期后禁止打开/下载媒体并自动停止查看器/视频/音频，阅后即焚消息禁止转发；TTL 媒体倒计时限制已完善 |
| 消息反应：标准 emoji / 自定义 emoji | ✅ | ✅ | 反应 chips、切换、右键打开回应者列表且列表用户可点击打开资料/会话；加载服务端可用反应列表（`messages.getAvailableReactions`）并优先展示最近使用反应（本地持久化、去重、最多 12 个），失败回退内置集合 |
| 付费反应（Paid reactions） | ✅ | ❌ | 未渲染/未发送 |
| 在线状态 / 输入状态 / 最后上线 / 成员数 | ✅ | ✅ | 头部状态文本 |
| 消息上下文菜单（消息/相册/服务/礼物） | ✅ | 🟡 | 覆盖批量媒体/服务菜单；新增联系人卡片添加到联系人、公开投票查看投票者、Story mention 打开 Story 与相册保存全部媒体；部分 subtype 专属菜单仍缺 |
| 选择模式 / 批量转发/复制/删除 | ✅ | ✅ | 选择栏提供全选按钮与快捷键、复制、转发、删除、批量保存选中媒体到目录 |
| 消息文本可选择复制 | ✅ | ✅ | Selectable + 菜单复制 |
| 富文本消息编辑器（标记语法/工具栏） | ✅ | 🟡 | 已支持 Markdown 语法发送与快捷键包裹选区；输入栏上方新增粗体/斜体/下划线/删除线/剧透/代码/链接格式工具栏 |
| 消息翻译（内联/窗口/目标语言） | ✅ | ✅ | 缓存、复制译文 |
| 语音转文字 / AI 摘要 / AI Compose | ✅ | 🟡 | 语音转写、消息 AI 摘要（`messages.summarizeText`）、输入 AI Compose（校对/加 Emoji/翻译 + `aicompose.getTones` 语气风格改写）；支持按聊天保存/应用 AI Chat Style（`aicompose.setChatStyle` 与草稿 `aiStyle` 解析）及自定义 AI 语气创建/删除（`aicompose.createTone/deleteTone`） |
| 消息特效 / 发送动画 | ✅ | ✅ | 附件面板打开特效选择器，拉取 `messages.getAvailableEffects`，发送时附带 `effect`，模式栏显示当前特效 |
| 静默发送 / 慢速模式提示 | ✅ | ✅ | 静默发送开关；群组慢速模式在输入栏上方显示间隔提示并映射 SLOWMODE_WAIT 错误 |
| 自毁消息 / Secret Chats 端到端加密 | ✅ | ❌ | Secret Chat 全链路未实现（高优先级缺口） |
| 定时消息：日期/重复/替换媒体 | ✅ | ✅ | 列表、立即发送、取消、文本/媒体重排 |
| 收藏/保存到 Saved Messages | ✅ | ✅ | 消息/相册菜单支持 |
| 会话内搜索 / 跳转高亮 | ✅ | ✅ | 搜索、日期/发送者过滤、上下文加载、返回最新 |
| 赞助消息 / Sponsored | ✅ | 🟡 | 参考 tdesktop 将赞助消息作为普通消息气泡追加到频道/Bot 历史末尾，仅标注"赞助/推荐"，支持标题/文案/按钮/媒体、点击打开与右键/按钮隐藏，支持曝光/点击上报及下一条轮换；支持右键举报广告并按服务端返回的原因选项提交（`messages.reportSponsoredMessage`，处理已举报/隐藏结果） |

## 4. 消息媒体与卡片

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 图片消息/相册网格/圆角归属/1–10 张复杂布局 | ✅ | ✅ | 2/3/4 行复杂 GroupedLayout；相册气泡显示发送者/转发来源/via bot/回复头并支持保存全部媒体；含相册截图测试 |
| 图片 caption / 宽图限宽 / 模糊/CD 背景 | ✅ | ✅ | 408 DIP 内容上限、占位背景；图片加载失败在气泡内显示错误，点击打开查看器后可重试 |
| 图片 spoiler / 缩略图预览 / 揭示 | ✅ | ✅ | 缩略图异步解码 + 模糊 + 揭示 |
| 图片查看器：缩放/平移/上一张下一张/相册/保存 | ✅ | ✅ | 独立窗口、透明标题栏可拖拽 |
| 视频查看器：流式播放/seek/时长 | ✅ | ✅ | loopback HTTP Range 流；支持播放倍速（0.5x/1x/1.5x/2x 本地持久化）、独立窗口画中画/全屏按钮与双击画面切换全屏；加载失败显示错误并可按 Retry 重新打开 |
| GIF/APNG 播放 | ✅ | ✅ | 后台解码，GIF/APNG 面板 |
| TGS 动态贴纸（tlottie） | ✅ | ✅ | purego/ffi 加载 tlottie，CGO_ENABLED=0 |
| 静态贴纸/WebP/贴纸包管理/搜索 | ✅ | ✅ | 贴纸包管理、搜索（分页加载更多）、安装/卸载 |
| 自定义 emoji 静态缩略图 / 行内 | ✅ | ✅ | 缓存与离线回退 |
| 语音消息：波形/seek/队列/倍速/音量 | ✅ | ✅ | Ogg Opus ffmpeg 转码回退、音量持久化 |
| 音频文件播放器 / 播放队列 | ✅ | ✅ | 大播放器窗口，支持 Space 播放/暂停、左右方向键 ±5s、Esc 关闭；系统媒体控制未接入 |
| 文件卡片 / 下载进度 / 取消/重试/打开/定位 | ✅ | ✅ | 点击文件卡片或缩略图可直接开始下载；下载窗口 + 持久文件归档 |
| 上传附件：文件/图片/位置/联系方式 | ✅ | ✅ | 地理位置/场所/联系人/投票/待办/音乐文件；视频封面等细分未做 |
| 自动下载规则（聊天类型/媒体/大小/计费网络） | ✅ | ✅ | 设置页与 metered 判断 |
| 网页预览卡片（标题/描述/站点/缩略图/路由） | ✅ | ✅ | URL/site/type/author 缓存 |
| 骰子 / Bot Game / Invoice / Giveaway / Story mention / Paid media | ✅ | 🟡 | 卡片与缓存已做；Invoice 仅 Telegram Stars，Giveaway 仅展示，Story 仅图片查看器复用 |
| 投票 / Quiz / 投票结果 | ✅ | ✅ | 创建、投票、结果，公开/匿名/多选；创建者可结束投票（`messages.editMessage` 关闭 poll，消息菜单/投票卡片入口）；公开投票支持查看投票者列表（`messages.getPollVotes`） |
| 待办列表 | ✅ | ✅ | 创建、勾选、进度 |
| 位置/场所/联系人卡片 | ✅ | ✅ | OSM 预览 + 手动坐标、发送联系人；点击收到的联系人卡片可预填姓名/电话并添加到联系人 |
| 直播/Story/Premium Gift 服务卡片 | ✅ | ✅ | Gift/Paid/Story 卡片；礼物购买/发送未做 |
| 图片/视频编辑器（裁剪/滤镜/画笔/文字/贴纸/天气/修剪/转 GIF） | ✅ | 🟡 | 头像/群头像/Story 裁剪编辑器与附件发送前的自由比例图片编辑器已支持左/右旋转 90°、水平翻转、亮度/对比度调节与黑白/复古滤镜（预览与输出一致）；画笔/文字/贴纸/天气与视频修剪/转 GIF 未做 |
| 消息媒体查看器（相册全屏体验/PiP/直播预览） | ✅ | 🟡 | 图片/视频独立窗口已有；单图消息仅查看该消息自身，相册内可前后切换且不越出相册；参考 tdesktop 图片查看器布局：前/后张按钮在左右两侧、缩放/Story/下载/关闭等功能按钮在底部居中；支持双击 100%/200% 切换与 Ctrl/Cmd+滚轮缩放；Live Photo 解析并显示标识、查看器可播放实况视频；媒体加载失败显示错误并可重试；PiP/全屏/多类型媒体流简化 |
| 圆形视频消息录制 / 语音录制 | ✅ | 🟡 | 已提供录制入口与不支持采集时的文件回退流程；原生采集录制未实现 |

## 5. 聊天输入与发送

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 文本输入 / Enter 发送 / Shift+Enter 换行 | ✅ | ✅ | TextArea + OnTextKey |
| 无写入权限时的输入栏处理 | ✅ | ✅ | 对齐 tdesktop：屏蔽用户仅显示解除屏蔽、未加入频道显示加入频道、广播频道无发帖权限显示静音/取消静音、未开始 Bot 显示启动按钮；群内禁言显示受限提示，仅允许媒体时禁用文本输入并保留附件 |
| 回复 / 编辑 / 取消编辑 | ✅ | ✅ | composer 模式条 |
| 草稿保存 / 恢复 / 按会话隔离 | ✅ | ✅ | SQLite 缓存 |
| Emoji 面板/分类/常用表情 | ✅ | ✅ | 分类与常用 emoji + 最近使用 emoji 分类（本地持久化、去重、最多 24 个） |
| Emoji 建议 / 自动替换 / 拼写检查 / 字典 | ✅ | 🟡 | 已支持 `:` 短代码建议弹窗与 Tab 插入、常见字符表情输入自动替换；拼写检查/词典未做 |
| 贴纸/GIF 面板、收藏 GIF、贴纸搜索 | ✅ | ✅ | 安装包、搜索、保存 GIF |
| 内联机器人 `@bot query` 结果 | ✅ | ✅ | 结果列表、远程缩略图缓存加载、分页加载更多（NextOffset）、switch_pm（自动 /start 参数）与 switch_webview（打开内联 Mini App）按钮、发送 |
| 内联/回复机器人键盘（URL/WebApp/callback/copy/send-text） | ✅ | ✅ | 渲染与回调 |
| WebApp 内嵌窗口 / WebApp JS bridge（initData/theme/events） | ✅ | 🟡 | 可打开 untrusted WebView 窗口；未注入 Telegram WebApp JS bridge |
| Bot 命令菜单 / `/command` 补全 | ✅ | ✅ | 打开 Bot 聊天拉取 `botInfo.commands`，输入 `/` 时弹出补全列表并插入命令 |
| 富文本粘贴 / Markdown 快捷格式 | ✅ | ✅ | 发送时解析 `**粗体**`、`_斜体_`、`__下划线__`、`~~删除线~~`、`||剧透||`、反引号代码、链接为 Telegram entities；支持 Cmd/Ctrl+B/I/U/K 与 Shift+S/P/M 包裹选区 |
| 静音发送 | ✅ | ✅ | 附件面板切换静音发送，`messages.sendMessage` 设置 silent，发送/取消后复位 |
| 输入附件：音乐、投票、待办、位置、联系人 | ✅ | ✅ | 投票/待办/位置/联系人/音乐文件上传（音频属性）均支持 |
| 发送前预览/媒体上传进度 | ✅ | 🟡 | 已增加附件发送预览箱（文件名、图片可进入自由比例编辑器旋转/翻转/滤镜后再发送、可编辑附言、切换剧透发送/发送/取消）；上传进度仍为 toast/有限状态 |
| 快捷回复 / 消息模板 / 业务快捷短语 | ✅ | ❌ | Business quick replies 未做 |
| 翻译输入/AI compose 输入 | ✅ | ✅ | 输入附件菜单 AI Compose：校对/加 Emoji/翻译当前草稿、语气改写与按聊天 AI Chat Style/自定义语气管理 |

## 6. 群组、频道、社区与管理

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 群组/频道资料编辑（标题/简介/头像） | ✅ | ✅ | 编辑对话框 + 方形裁剪 |
| 成员列表 / 搜索 / 移除 / 邀请 | ✅ | 🟡 | 成员列表/搜索/移除/提权/降权 + 成员面板按用户名邀请（`channels.inviteToChannel`/`messages.addChatUser`），支持逗号/空白分隔批量邀请并保留失败项重试，并可从联系人选择器多选联系人批量邀请；成员权限细分仍简化 |
| 管理员权限编辑（完整 ChatAdminRights） | ✅ | ✅ | 含帖子/编辑/话题/Stories/匿名/加管理员/私聊/标签/关联/欢迎 |
| 邀请链接管理（多链接/过期/次数/审批/撤销/过滤） | ✅ | ✅ | 含 all-admin、request-needed、复制/导出/二维码展示 |
| 加入申请审批 | ✅ | ✅ | 列表、接受/拒绝 |
| 讨论组/关联频道入口 | ✅ | ✅ | `linked_chat_id` + 预览/打开 |
| 社区/公告/频道预览与加入 | ✅ | ✅ | 公开预览、邀请预览、加入流程 |
| Topics/论坛超级群 | ✅ | ✅ | 主题列表、创建（可选 6 种默认图标颜色）、主题内收发与未读；支持右键重命名/关闭重开/置顶取消置顶 |
| 频道路由/评论线程完整浏览 | ✅ | ✅ | 频道帖子页脚显示评论数并可点击打开评论线程对话框：加载讨论根消息与回复、内嵌发评论、跳转讨论组 |
| 默认权限 / 慢速模式 / 全局 TTL | ✅ | ✅ | 群组默认成员权限编辑、超级群慢速模式（10s–1h）、全局 TTL 默认设置均已实现 |
| 管理员日志（Admin Log） | ✅ | ✅ | 频道信息面板进入，支持搜索/刷新/按事件类型筛选与常见事件文案（标题/简介/用户名/邀请/封禁/管理员/慢速/TTL/默认权限等） |
| 频道统计（消息/订阅/增长图） | ✅ | 🟡 | 频道信息面板进入，支持广播频道/超级群关键指标、周期与活跃成员；已解析 GrowthGraph（含异步 token 轮询）并绘制增长趋势图；更多图表类型未做 |
| 转让群主 / 选择未来所有者 | ✅ | 🟡 | 创建者可在成员菜单转让群主（`messages.editChatCreator`，支持 2FA 密码；未来所有者暂未做） |
| Boosts / 助力 / 频道礼物 | ✅ | 🟡 | 只读助力状态页（等级/总助力/当前等级/礼物助力/复制助力链接）；购买助力与频道礼物属商业化暂缓范围 |
| 创建抽奖/赠送 | ✅ | ❌ | 仅展示 Giveaway 卡片 |
| 社区/News/隐藏频道/兴趣设置 | ✅ | ❌ | 社区发现与 News 设置缺失 |
| 消息管理：举报/批量删除/限制成员 | ✅ | 🟡 | 单消息删除/举报用户；群内受限成员列表与解除限制已做；成员菜单支持按时长限制成员（10m/1h/1d/1w/永久禁言），批量审核/完整权限细分仍简化 |

## 7. 资料页、联系人、隐私

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 个人资料编辑（名字/用户名/Bio/头像） | ✅ | ✅ | 用户名可用性检查、头像裁剪上传 |
| 联系人：添加/编辑/删除/备注/CSV 导入导出 | ✅ | ✅ | 电话校验、备注持久化 |
| 拉黑/解黑/黑名单加载同步 | ✅ | ✅ | `contacts.block/unblock/getBlocked` |
| 举报用户（spam） | ✅ | ✅ | `account.reportPeer` |
| 资料页按钮：发消息/复制用户名/链接/电话/通话 | ✅ | ✅ | 含 Stories 入口 |
| 共同好友/相似频道/推荐 | ✅ | 🟡 | 资料信息面板支持共同群组与相似频道列表；相似用户/全局推荐未做 |
| Bot 信息页（命令/权限/描述） | ✅ | 🟡 | 资料展示 Bot 描述/命令列表/隐私政策链接；Bot 菜单按钮可在聊天头部打开 WebApp；权限信息未完整展示 |
| 礼物/收藏礼物资料页 | ✅ | ❌ | 未实现礼物资料页 |
| 用户资料 Stories 列表/归档 | ✅ | ✅ | 活跃故事/查看/回应；资料页完整归档未做 |
| 头像裁剪编辑器 | ✅ | ✅ | 拖动/缩放/512 JPEG |
| 联系人亲密度/Close Friends | ✅ | ✅ | 设置隐私页管理密友列表（`contacts.editCloseFriends`），资料页显示密友标记 |
| 隐私设置（多个开关 + allow/never 例外） | ✅ | ✅ | 覆盖最后在线/头像/通话/P2P/手机号/群组/语音/转发/添加方式/简介/生日/保存音乐，含 allow/never 例外 |
| 拉黑列表同步 | ✅ | ✅ | 设置内页面 |
| 分享联系方式 / 二维码名片 | ✅ | ✅ | 资料页打开二维码名片并可复制链接；联系人选择器包含自己的联系方式可发送 vCard |

## 8. 设置

| tdesktop 设置分类 | Graem 状态 | 备注 |
|---|---|---|
| Main / Account（资料/用户名/电话/Bio/头像） | ✅ | 含 Add to story/Stories archive；设置页整体参照 bowel 重设计（分组侧栏/搜索/统一行样式） |
| Notifications（总开关/声音/预览/按聊天规则/反应通知） | 🟡 | 全局桌面通知/声音/预览开关 + 自定义提示音文件（wav/mp3/ogg/flac/m4a 等，后台解码、失败回退默认音）+ 按聊天 mute/preview/sound/story mute；新增账号级反应通知设置（消息回应/Story 回应/投票结果的通知范围与预览，`account.get/setReactionsNotifySettings`）与按聊天类型默认通知（私聊/群组/频道静音、预览、提示音，`account.get/updateNotifySettings`） |
| Privacy & Security（隐私/拉黑/两步验证/设备/Passcode/Passkeys） | 🟡 | 隐私/2FA/设备/Passcode/自动锁定/Passkey 列表/已屏蔽用户列表与解除屏蔽；新增 Chat 设置敏感内容开关（`account.get/setContentSettings`）；恢复邮箱修改、高级例外缺 |
| Devices/Active Sessions | ✅ | 列表、终止单个/其他 |
| Chat Settings（背景/字体/密度/输入/翻译/自动下载） | ✅ | 新增独立 Appearance 页：深浅色分段、bowel 主题色预设色板、缩放/字号/密度/背景/本地壁纸/动效/高对比度；Chat 页保留语言/翻译/发送方式/敏感内容开关 |
| Folders | ✅ | 创建/重命名/删除/颜色/排序、归档及自定义标签未读徽标；过滤规则含类型（联系人/非联系人/群组/频道/Bot）、排除（静音/已读/归档）与按会话 Include/Exclude |
| Stickers & Emoji | ✅ | 设置页贴纸包管理/移除/通过链接或短名添加；表情面板搜索/卸载；emoji 分类与自定义 emoji 基础 |
| Calls | ✅ | Calls 设置页提供通话音量/铃声/降噪与系统默认输出/输入/摄像头展示；来电/去电响铃按铃声音量循环播放并随接通/挂断停止，支持自定义铃声文件（后台解码、失败回退默认铃声）；原生设备枚举与通话媒体引擎属暂缓范围 |
| Advanced（代理/连接/网络/日志/更新） | 🟡 | 代理/连接/日志设置；其他高级项缺 |
| Data & Storage（缓存/媒体清理/数据库压缩/下载路径） | ✅ | 缓存统计、清理、Compact、下载目录 |
| Language | 🟡 | 仅 en / zh-Hans；无完整语言包与动态切换重启提示完整流 |
| About | ✅ | 版本/简介/Quit |
| Passkeys | ✅ | 独立设置页加载通行密钥列表并删除；Passkey WebAuthn 注册登录属暂缓范围 |
| Premium / Stars / Credits | 🟡 | Stars 余额/交易/TON/充值档位/Premium 推广展示；实际购买执行未做 |
| Business | 🟡 | Chat links 列表/创建/删除；Greeting/Away/Working hours/Quick replies/Chatbots/Location/Intro 未做 |
| News / Hidden channels / Interests | ❌ | 未实现 |
| Websites | ✅ | 网站授权会话列表、终止单个或全部网站会话 |
| Dictionaries / Dictation / Spellchecker | ❌ | 未实现 |
| Global TTL / Self-destruction defaults | ✅ | 隐私与安全页可读取/设置新聊天默认自动删除时长 |
| Power Saving / Experimental / FAQ / Support | 🟡 | Power Saving 设置页（禁用自动下载/通知声音/减少动画）；Advanced 页提供 FAQ/Support 链接；Experimental 页面未做 |
| Auto-lock 定时 / 应用锁 | ✅ | 手动 passcode 锁 + 应用窗口无活动自动锁定（Off/1/5/15 分钟/1 小时，本地配置持久化） |
| 表情/贴纸/主题高级管理 | 🟡 | 基础主题/云主题/贴纸包管理（上下调整顺序、复制分享链接）；主题编辑器/分享已补 |

## 9. Stories

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 活跃 Stories 查看（图片/视频，上一张/下一张） | ✅ | ✅ | 复用照片/视频查看器，自动已读/浏览数 |
| 他人资料页 Stories 列表 | ✅ | ✅ | `stories.getPeerStories` |
| Story 回应（标准 emoji 菜单） | ✅ | ✅ | `stories.sendReaction` 菜单，与消息共享最近使用回应优先；自定义 emoji/付费回应未做 |
| 发布图片 Story + caption + 置顶 | ✅ | ✅ | `stories.sendStory`，24h、allow-all |
| 发布视频 Story / 多图 / 相册 | ✅ | ⏸ | 仅图片 Story；视频/相册未做 |
| Story 草稿 / 发布前编辑器（裁剪/文字/贴纸/天气/音乐/区域） | ✅ | 🟡 | 已有照片草稿持久化、9:16 裁剪、隐私选择与发布前编辑入口（链接/天气/位置/建议回应媒体区域添加 + Markdown 富文本 caption 实体与格式工具栏），查看器展示富文本 caption/媒体区域并支持链接点击、位置区域打开地图与建议回应发送，Story 照片 5 秒自动切下一条；发布前编辑器显示可拖拽的 72×128 照片预览，媒体区域支持垂直顶部/中部/底部与水平左/中/右位置预设，并可在预览中直接拖拽调整位置；手绘贴纸与音乐未做 |
| Story 隐私规则 / Close Friends / 选择联系人 | ✅ | ✅ | 发布时可选择所有人/联系人/密友/指定联系人（多选）隐私规则 |
| Story 归档列表/删除/置顶 | ✅ | ✅ | `getStoriesArchive`/`deleteStories`/`togglePinned` |
| Story 浏览者列表/统计 | ✅ | ✅ | 归档 Story 可打开浏览者列表，显示浏览/转发/回应计数、用户、时间与回应 emoji |
| Story 链接/举报/隐藏/归档状态细分 | ✅ | ✅ | 查看器菜单支持导出复制 Story 链接、举报 Story、隐藏该用户 Stories；归档列表区分置顶/删除 |
| Story 发布的视频 TDM/转码 | ✅ | ❌ | 依赖视频元数据与上传/编码 |

## 10. 通话

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 1:1 语音呼叫信令（request/accept/confirm/discard） | ✅ | ✅ | 使用 `gotd/td/telegram/calls` |
| 来电/去电窗口、接听/拒接/挂断、计时、静音按钮 | ✅ | ✅ | 独立窗口/内嵌对话框，无视频画面 |
| 麦克风采集 / 扬声器播放 / 音频 RTP 编码 | ✅ | ⏸ | 当前 Conn 轨道未接采集/播放，媒体静音 |
| 1:1 视频通话 / 摄像头采集 | ✅ | ⏸ | 仅音频信令，无视频轨 |
| 群组通话 / 频道直播 / 屏幕共享 | ✅ | ❌ | `calls/group`, `broadcast` 未做 |
| 通话设置（输入输出设备/铃声/音量） | ✅ | ❌ | 未做 |
| 通话评分 / 信号条 / emoji 指纹 | ✅ | 🟡 | 已接通话结束 1–5 星评分与评论弹窗（`phone.setCallRating`，记录通话 InputPhoneCall）；信号条/emoji 指纹未做 |
| 通话服务消息状态（未接/忙碌/呼入/呼出/视频/时长/群呼） | ✅ | ✅ | 含回拨菜单 |

## 11. 支付、Stars、Premium、Gifts、TON、Business

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| Invoice/Pay 卡片 + Telegram Stars 支付 | ✅ | ✅ | `payments.getPaymentForm` + `sendStarsForm`（XTR） |
| Paid media 解锁 + 实时解锁更新 | ✅ | ✅ | `OnPaidMediaUnlocked` 更新状态/基础项 |
| 银行卡/Stripe/SmartGlocal 结账 | ✅ | ⏸ | 支付相关整体暂缓；已实现路径仅支持 Stars XTR |
| Stars 余额 / 交易历史 / 充值档位展示 | ✅ | ✅ | Stars 设置页 |
| Stars 充值 / Premium 实际购买执行 | ✅ | ⏸ | 仅展示与跳转 Bot URL；支付相关开发暂缓 |
| Premium 推广页 / 订阅状态 | ✅ | 🟡 | 仅设置页文本与档位；完整 Premium 页/限制/购买属支付暂缓范围 |
| Giveaway 创建/参与/结果 | ✅ | 🟡 | 卡片展示；创建/参与/抽奖管理属支付/商业化暂缓范围 |
| 礼物目录/购买/赠送/转赠/拆分/铸造/拍卖/转售/TON onchain | ✅ | ⏸ | 仅礼物服务消息展示；支付/商业化开发暂缓 |
| 付费反应 / Stars 支出明细细化 | ✅ | ⏸ | 未做；支付相关开发暂缓 |
| TON 余额展示 | ✅ | ✅ | Stars 页 TON balance |
| TON 充值/提现/转账/链上操作 | ✅ | ⏸ | 未做；支付相关开发暂缓 |
| Business Chat Links | ✅ | ✅ | 列表/创建/复制/删除 |
| Business 自动化：Greeting / Away / Working hours / Quick replies / Shortcut messages / Chatbots / Location / Intro | ✅ | ⏸ | 仅 Chat Links；其余未做 |
| Business 按钮/Webhooks/管理权限 | ✅ | ⏸ | Business 自动化整体暂缓 |
| 礼物/收藏/交易市场 | ✅ | ❌ | 未做 |

## 12. 机器人、Mini Apps 与 Passport

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| Inline bot 查询结果 / 发送 | ✅ | ✅ | `messages.getInlineBotResults` + 发送 |
| Inline/Reply 键盘按钮与回调 | ✅ | ✅ | URL/WebApp/Callback/Copy/SendText |
| WebApp 内嵌 WebView 窗口 | ✅ | ✅ | untrusted 页面 |
| WebApp JS bridge（initData / theme / events / close / sendData） | ✅ | ⏸ | 未注入；真实 Mini App 鉴权/交互不完整 |
| Bot Attach WebView / URL 授权 / 网页登录 | ✅ | ❌ | 未做 |
| Bot 命令菜单与补全 | ✅ | ✅ | 输入 `/` 弹出匹配命令并补全 |
| Telegram Passport（加密表单/证件/扫码上传） | ✅ | ❌ | `passport/` 整块未实现 |
| GIF/Sticker/AI 搜索机器人 | ✅ | 🟡 | 贴纸搜索分页已有；GIF 面板支持内联 @gif Bot 搜索、远程缩略图、分页加载更多并发送；AI 搜索仍简化 |

## 13. 主题、外观与语言

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| Light / Dark / System 主题 | ✅ | ✅ | 纸墨主题完整覆盖：侧栏 Paper2/内容 Paper 分栏、Raised 选中 chip、中性选中行、Accent/OnAccent 角标、纸墨搜索/输入/回复栏、细滚动条、对比度感知 AccentText 与 Raise Sans 字体 |
| 云主题 / Accent / 消息渐变 / 壁纸 | ✅ | ✅ | `account.getThemes`、云壁纸缓存 |
| 本地背景 + 聊天背景 | ✅ | ✅ | 4 套本地背景 + 云壁纸 + 自定义本地图片背景（选择/清除） |
| 主题编辑器 / 主题分享 | ✅ | 🟡 | Appearance 页支持内置主题色预设、自定义 #RRGGBB 强调色输入与 .graemtheme 主题导入/导出；完整主题编辑器未做 |
| 界面缩放 / 消息字体/密度 | ✅ | ✅ | 设置页滑块/选项 |
| 多语言完整包 / 动态切换 | ✅ | 🟡 | 仅 en/zh-Hans |
| 高对比度/减少动画/无障碍主题 | ✅ | 🟡 | 设置项支持减少动画（`Context.SetMotion(MotionReduced)`）与高对比度模式（Appearance 开关，增强边框/次级文字/焦点环/滚动条对比度）；其他无障碍主题未做 |
| 字体/标注/表情外观精细设置 | ✅ | ❌ | 未做 |

## 14. 搜索、导出与数据管理

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 全局搜索（范围/过滤器/日期/文件夹/发送者） | ✅ | ✅ | `searchGlobal` + 全局过滤/建议/近期 |
| 会话内搜索、跳转上下文、返回最新 | ✅ | ✅ | 搜索范围/日期/发送者/加载更多 |
| 共享媒体标签页（图片/文件/链接/语音/音乐） | ✅ | ✅ | 分页加载 |
| 消息链接解析/复制/跳转 | ✅ | ✅ | `t.me`/`tg://`/`t.me/c` |
| 管理员日志/频道统计 | ✅ | ✅ | Admin Log 与频道统计均已实现 |
| 导出聊天 HTML/JSON + 媒体 | ✅ | ✅ | ZIP、联系人 CSV、可选媒体 |
| 导出更细粒度选项/大数据流式 | ✅ | 🟡 | 支持 HTML/JSON、近 7/30/90 天与自定义日期范围、媒体开关、后台导出 |
| 本地数据库加密/缓存管理/压缩 | ✅ | ✅ | XTS SQLite、清理、Compact |
| Trusted peers / 完整离线状态 | ✅ | ⏸ | 未完整镜像 |
| 存档/收藏/离线收藏消息高级同步 | ✅ | 🟡 | 基础收藏/缓存，完整离线同步缺 |

## 15. 平台、桌面集成与工程质量

| 功能 | tdesktop | Graem 状态 | 备注 |
|---|---|---|---|
| 桌面托盘 Show/Quit、窗口状态记忆 | ✅ | ✅ | 托盘图标/窗口几何 |
| 单实例运行 | ✅ | ✅ | `RequestSingleInstanceLock` 单实例锁，重复启动自动转发并聚焦已有主窗口 |
| 系统通知、点击打开会话、未读 Badge | ✅ | ✅ | 通知点击回到会话；Badge |
| 通知声音 / 静音规则 / 透传预览 | ✅ | ✅ | 生成提示音 + 按聊天配置；系统声音/铃声库缺 |
| 快捷键与菜单栏 | ✅ | 🟡 | 核心快捷键 + 应用菜单；完整键位映射/冲突/自定义快捷键缺 |
| 无障碍标签 / 键盘导航 / 屏幕阅读器 | ✅ | 🟡 | 标签/焦点/部分菜单；完整 audit 未做 |
| 拼写检查 / 系统词典 | ✅ | ❌ | 未做 |
| 多平台构建（Linux/macOS/Windows/arm64） | ✅ | ✅ | `just package-all` |
| 安装包/代码签名/公证/自动更新 | ✅ | ❌ | 仅生成产物；签名/更新通道未做 |
| 日志/诊断/性能看门狗 | ✅ | ✅ | zap 轮转 + gotd bridge + UI watchdog |
| 长聊天性能与 UI 线程保护 | ✅ | 🟡 | 已做虚拟列表/异步化/看门狗；自定义 emoji 改为批量请求与按文档独立信号刷新，避免单条消息内多个自定义 emoji 造成整条消息重复重建卡顿；缺少系统化性能基准/回归 |
| 全文/离线搜索缓存 | ✅ | 🟡 | 近期搜索与消息缓存；本地搜索缓存范围简化 |
| 账号/会话加密存储与恢复 | ✅ | ✅ | AES-GCM session + XTS cache；缺 trusted peers |
| 测试/截图回归/无头 UI | tdesktop 自有体系 | ➕ | MyGo `ui.NewTester` headless 测试 + 截图测试 + fake Service/Store |

---

## 对齐结论：缺失与需优化清单

### P0 — 高优先级缺失（核心聊天体验/安全）

1. **Secret Chats（端到端加密 1:1）**：完整缺失（请求/接受、删除、TTL、自毁、截图提示、独立缓存）。
2. **发送输入完整性**：富文本格式工具栏/Markdown 快捷输入已完成、emoji 输入建议、拼写检查/词典、Bot 命令补全已完成、静音发送已完成、消息特效已完成、无写入权限输入栏按 tdesktop 隐藏/切换动作按钮已完成、语音/圆形视频录制、附件发送预览/音乐附件。
3. **消息/媒体渲染细化**：文本 spoiler 点击揭示、查看/转发计数、TTL 媒体倒计时限制、live photo、视频 PiP/全屏/查看器细节、完整 subtype 右键菜单、赞助消息。
4. **群组管理缺口**：默认权限、慢速模式、全局 TTL、Admin Log、频道统计、转让群主、Boosts/抽奖创建、完整评论线程与受限成员管理。
5. **资料/联系人缺口**：Bot 信息页、相似频道/共同好友、Close Friends、分享联系人/二维码名片、资料页完整 Stories/礼物 tab。
6. **设置缺口**：Calls 设置、自动锁定计时、通知细分（反应通知/账号级）、文件夹高级过滤、更多语言、高对比度/动画偏好、Power Saving、Dictionaries、Global TTL、完整 Stickers/Emoji 管理。
7. **离线/缓存补齐**：trusted peers 与更完整离线会话/搜索状态（暂缓项，但属核心数据安全）。

### P1 — 重要但可分期

8. **媒体编辑器**：图片编辑器（裁剪/滤镜/绘制/文字/贴纸/链接/天气）、视频编辑器（修剪/录音/TGIF/字幕）、Story 编辑器/草稿/视频 Story/隐私规则。
9. **Stories 完善**：浏览者列表、自定义 emoji/付费回应、举报/导出链接/隐藏、Story 相册/多图、资料页归档。
10. **Calls 多媒体**：音频采集/播放与 RTP 引擎、视频轨、群组通话/直播/屏幕共享、通话设置/铃声/设备选择/评分/emoji 指纹。
11. **支付与商业化完整链路（⏸ 暂缓）**：非 Stars 结账、Stars 充值/Premium 实际购买、礼物目录/发送/铸造/拍卖/转售/TON 链上操作、Giveaway 创建/参与、付费反应。
12. **Business 自动化**：Greeting/Away/Working hours/Quick replies/Shortcut messages/Chatbots/Location/Intro。
13. **Mini Apps/Passport**：WebApp initData JS bridge、Bot attach/URL 授权、Passport 加密表单/证件/扫码。

### P2 — 平台与高级能力

14. **News/Community 生态**：News Feed、隐藏频道、兴趣、社区发现、相似 peer、推荐。
15. **AI 能力**：AI Compose、Tone/Chat Styles、语音转文字、语音搜索。
16. **发布与平台**：代码签名/公证、安装器元数据、自动更新、崩溃上报/诊断完善、完整多语言包。
17. **无障碍/键盘/性能**：完整 tdesktop 风格快捷键映射、自定义快捷键、键盘焦点顺序/屏幕阅读器审计、长聊天/媒体基准测试。
18. **视觉/主题高级能力**：主题编辑器/分享、高对比度主题、减少动画、精细字体/表情外观、系统媒体控制。

### 需要优化（现有功能质量）

- 聊天列表/文件夹：高级过滤规则、批量操作、更多列表排序/视图选项。
- 消息菜单：按 subtype 补齐动作（poll/todo/contact/giveaway/invoice/story/game/audio），统一快捷键提示与菜单行为。
- 媒体查看器：统一图片/视频/音频/GIF/Story 全屏查看体验，补齐 PiP、全屏、加载/失败/重试细节与键盘导航。
- 音频：系统媒体控制、跨会话队列恢复、更细 seek/波形交互。
- 视频：RTMP/直播预览、较完整播放器控制条、缓存策略与错误恢复。
- 通知：分组/响铃选择/静音时长精细度、反应通知、窗口 focus 判断细节。
- 设置：窗口与内嵌两种形态布局一致性、加载/错误态统一、字段校验与保存反馈统一。
- 数据与性能：长聊天滚动/混合媒体基准、缓存读写延迟指标、后台任务取消与内存上限监控。
- 测试与回归：为所有支持 subtype 增加 golden 截图与边界测试；补充真实设备/多平台回归。

---

## 对齐 tdesktop 的开发计划

> 说明：用户已明确暂缓的项目（WebApp JS bridge、视频 Story、Business 自动化、**所有支付/商业化相关开发**、通话音视频媒体引擎、Passkey WebAuthn/恢复邮箱确认）单独列在“暂缓池”，不进入当前执行阶段；其余按优先级推进。已上线的 Stars 发票/Paid Media 解锁/Stars 余额展示保留维护，但不再扩展支付能力。

### 阶段 1 — 核心聊天与安全（P0，当前优先）

**目标**：补齐普通聊天用户最常感知的缺口，并解决 Secret Chats 级安全能力。

- Secret Chats 端到端基础：
  - `messages.requestEncryption`/`acceptEncryption`，密钥协商与本地加密存储；
  - Secret Chat 对话特殊标识、消息收发、删除/自毁/截图提示；
  - 独立缓存与禁止转发/引用约束。
- 输入体验升级：
  - 富文本输入工具栏/Markdown 快捷语法（粗体/斜体/删除线/代码/引用/spoiler/链接）（已支持 Markdown 语法与快捷键）；
  - Emoji 输入建议、拼写检查/词典、Bot 命令 `/` 补全（已完成）；
  - 静默发送、消息特效选择（已完成）、附件预览箱已完成、音乐附件已完成；
  - 语音/圆形视频录制（已提供 UI/流程与文件回退；原生采集未实现）。
- 消息渲染补齐：
  - 文本 spoiler 点击揭示/遮罩；
  - views/forwards 计数、TTL 媒体倒计时、live photo 兼容；
  - 补齐各 subtype 上下文菜单与工具提示；
  - 赞助消息展示占位/隐藏策略（已完成卡片加载、曝光/点击上报与隐藏）。
- 群组/频道管理补全：
  - 默认权限、慢速模式、全局 TTL；
  - Admin Log 查看与过滤（已完成基础查看/搜索）；
  - 频道统计关键计数已完成，图表暂未绘制；
  - 转让群主已完成，未来所有者暂未做；
  - Boosts/礼品/抽奖创建与参与入口；
  - 评论线程/受限成员完善。
- 验收：无头 UI 测试 + 单元测试覆盖新增状态机/解析；长聊天与输入性能回归；`just check` 全绿。

### 阶段 2 — 资料、联系人与设置完整性（P1）

- 资料页补齐：Bot 信息/命令、相似频道/共同好友、Close Friends、资料页 Stories/礼物 tab、联系人分享/二维码名片。
- 设置页补全：
  - Calls（设备/铃声/音量/隐私落地）、自动锁定计时；
  - 通知细分（反应通知、账号级、静音规则）；
  - 文件夹高级过滤（类型/静音/已读/归档/按聊天 Include/Exclude）已完成；
  - 多语言扩展机制（完整语言包可逐步接入）；
  - Stickers/Emoji 管理、Power Saving、Dictionaries、Global TTL；
  - 主题减少动画已完成，高对比度/字体精细设置待补。
- 验收：每个设置项有独立 UI 测试/持久化测试；缓存与配置兼容旧数据。

### 阶段 3 — 媒体编辑器与 Stories 完整能力（P1）

- 图片编辑器：裁剪/增强/绘制/文字/贴纸/链接/天气。
- 视频编辑器：修剪、GIF 导出、视频封面/声音编辑、Story 区域。
- Story：视频/多图 Story 发布、草稿、隐私规则、Story 编辑器（媒体区域已支持链接/天气/位置）、浏览者列表、自定义 emoji/付费回应、举报/导出链接/隐藏。
- 媒体查看器统一：Gallery 全屏、PiP、键盘/手势、加载失败重试、TTL 媒体。
- 验收：编辑器输出与预览截图回归；Story API 状态机测试；媒体缓存上限/性能测试。

### 阶段 4 — 群组/社区/News 与搜索管理（P1/P2）

- 社区/News Feed 基础：列表、隐藏频道、兴趣设置、推荐频道/相似 peer。
- Admin Log/频道统计 UI 完善，社区求助/申请列表等。
- 搜索扩展：频道内筛选、共享媒体过滤、离线缓存搜索增强。
- 验收：Feed/社区无头页面测试；搜索分页/过滤回归。

### 阶段 5 — 支付、Stars、Gifts、TON（⏸ 整阶段暂缓）

按用户要求，支付/商业化相关开发整体暂缓，不进入当前迭代：

- 非 Stars 支付结账流程（Stripe/SmartGlocal）与支付验证 Web 流程。
- Stars 充值 / Premium 实际购买。
- Gifts 目录/发送/铸造/拍卖/转售/TON 链上操作。
- Giveaway 创建/参与/结果管理。
- 付费反应与商业化管理页面。
- 已实现的 Stars 发票/Paid Media 解锁/Stars 余额/TON 余额/Business Chat Links 仅保持现状与必要修复，不扩展。

### 阶段 6 — 平台与发布（P2）

- 安装包元数据、macOS/Windows 签名与公证、Linux 包格式、自动更新与版本通道。
- 完整快捷键映射/自定义快捷键、焦点顺序与无障碍审计。
- 多语言语言包系统、完整中英文校对。
- 性能基准/长聊天与媒体回归体系、崩溃诊断增强。
- 验收：`just package-all` 与各平台产物体检；隐藏窗口/无头测试覆盖键盘与无障碍路径。

### 暂缓池（按用户明确要求先暂缓，阶段 1–6 完成后重新评估）

1. **Telegram WebApp JS bridge**（initData/theme/events/sendData/close + Bot attach web view/URL 授权）。
2. **视频 Story 发布/相册/Story 草稿编辑器中的视频能力**。
3. **更丰富的 Business 自动化**（Greeting/Away/Working hours/Quick replies/Shortcut messages/Chatbots/Location/Intro）。
4. **所有支付/商业化相关开发**：Stars 充值/Premium 实际购买、银行卡结账与验证、Gifts/TON 链上操作、Giveaway 创建/参与、付费反应及商业化管理页面。现有 Stars 发票/Paid Media 解锁/余额展示仅维护不再扩展。
5. **通话音视频媒体引擎**（麦克风/扬声器/摄像头 RTP、视频通话、群组通话/直播/屏幕共享）。
6. **Passkey WebAuthn 注册/登录、恢复邮箱修改与验证码确认**；一并暂缓 trusted-peer 全量缓存对齐。

### 暂缓以外的直接下一步建议

1. 先做 **Secret Chats 基础** + **输入体验升级（富文本/Bot 命令/静音/特效）** 与 **subtype 菜单/渲染补齐**。
2. 随后补 **群组管理（默认权限/慢速/Admin Log/频道统计）** 与 **资料页/设置页缺失项**；全局 TTL 已先行完成。
3. 支付/商业化与其余暂缓池项目保持冻结，只有用户解禁后再排期；每阶段结束运行 `CGO_ENABLED=0 just check` 并阶段性提交。

---

## tdesktop 探索索引

- 账号/认证/多账号：`tdesktop/Telegram/SourceFiles/intro/`、`main/`（`main_account.cpp`、`main_session.cpp`）
- 设置页：`settings/sections/`（active sessions、advanced、blocked、business、calls、chat、credits、dictation、folders、global TTL、information、local passcode、local storage、main、news、notifications、passkeys、premium、privacy & security、shortcuts、silent send、stickers、websites 等）
- 聊天气泡/消息：`history/`、`history/view/`、`history/admin_log/`
- 媒体/播放/编辑器：`media/`、`editor/`、`chat_helpers/`、`boxes/`
- 通话：`calls/`（`calls_call.cpp`、`calls_instance.cpp`、`calls_panel.cpp`、`calls_video_*`、`calls/group/`、`calls/broadcast/`）
- 机器人/Mini Apps：`inline_bots/`、`chat_helpers/bot_command.cpp`、`chat_helpers/bot_keyboard.cpp`、`boxes/url_auth_box*`
- Passport：`passport/`
- 支付/商业：`payments/`、`settings/business/`、`boxes/star_gift_*`、`boxes/send_story_*`、`info/peer_gifts/`
- 搜索/导出/缓存：`export/`、`storage/`、`dialogs/`、`overview/`
- 主题/UI 控件：`ui/`、`settings/settings.style`、`settings/settings_common.*`
