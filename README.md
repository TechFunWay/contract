# 合同管家（contract）

面向个人与小微团队的轻量合同管理 Web 应用：把常用合同沉淀为"模板 + 字段"，生成合同时填表即得，一键打印、另存为 PDF 或导出 Word；签完还能把已签合同录入「合同档案」，上传扫描件长期留存。

基于 [smallgo](https://gitee.com/TechFunWay/smallgo) 应用框架实例化（Go/Gin/GORM/SQLite + Vue 3/TS/Vite/Pinia/Tailwind），与家族应用（bill、reminders、rental、worklog）同构，默认端口 **8911**。

## 界面预览

> 以下截图为 v0.2.0 实拍，数据为演示用示例数据。

**工作台**：合同与模板一屏总览

![工作台](images/screenshots/contract-pc-home.png)

**合同模板**：富文本正文 + 自定义字段，保存为模板即可复用

![合同模板](images/screenshots/contract-pc-templates.png)

**合同列表**：草稿 / 生效 / 归档状态一目了然，支持关键字筛选

![合同列表](images/screenshots/contract-pc-contracts.png)

**填写合同**：填表单即得正文，金额大写自动转换

![填写合同](images/screenshots/contract-pc-editor.png)

**打印视图**：A4 版式 + 手写签名横线，一键打印、另存 PDF 或导出 Word

![打印视图](images/screenshots/contract-pc-print.png)

**数据备份**：快照备份、一键恢复与本地上传恢复

![数据备份](images/screenshots/contract-pc-backups.png)

**手机端**（390 × 844）：列表与工作台

<p>
  <img src="images/screenshots/contract-mobile-contracts.png" width="300" alt="手机端合同列表" />
  <img src="images/screenshots/contract-mobile-home.png" width="300" alt="手机端工作台" />
</p>

其余截图（模板编辑器、用户管理、手机端填写页）见 [images/screenshots/](images/screenshots/)，同一套图也随发行目录分发（`release/<版本>/screenshots/`）。

## 功能一览

- **合同模板**：富文本正文编辑（标题、加粗、列表、对齐…），正文中插入自定义字段占位符（甲方名称、金额、日期……），整体保存为模板
- **字段设计**：单行/多行文本、数字、日期、下拉选择；必填、填写宽度、占位提示；可增删改排序
- **生成合同**：选模板 → 填表单 → 占位符自动代入；留空字段渲染为下划线空位，打印后可手工补填
- **快照存储**：合同保存模板正文与字段定义的完整快照，模板后续修改不影响已生成的合同
- **状态管理**：草稿 → 生效 → 归档；签订日期与备注；关键字/状态/模板筛选
- **导出 PDF / Word**：独立 A4 打印视图，一键调起浏览器打印或"另存为 PDF"；同一份正文还能导出 `.docx`，字号、行距、页边距、表格框线与打印版一致，方便在 Word / WPS 里续写、盖章或走内部审批
- **合同档案（录入归档）**：已签合同可以手动登记合同编号、类型、相对方、金额、签订/到期日、履约状态和备注；支持上传 PDF / JPG / PNG / WebP 签署扫描件（单个不超过 20MB，每份档案最多 20 个），可在线预览、下载、删除，并按关键字、状态筛选搜索；也可从已生成的合同点「转入合同档案」自动带入标题、签订日期和备注
- **框架能力**：登录认证、飞牛 NAS 一键登录、用户管理、系统配置、备份、审计日志、明暗主题、赞赏支持、版本检查

## 安装与使用（零基础照着做）

### 0. 先搞懂一件事：它是网页服务

- 这个程序**没有桌面图标，也不是双击就出界面的软件**。它启动后是一个在电脑上后台运行的服务，你用**浏览器**（Chrome、Edge、Safari 都行）打开一个网址来使用。
- 启动时弹出的**黑色命令行窗口就是服务本身**，用的时候**别关它**——关掉窗口，网站就停了。
- 第一次打开要**注册**账号，**第一个注册的账号自动成为管理员**（拥有全部权限）。
- 双击`.exe`「看起来没反应」不是故障，请按下面「方式一：Windows」做一个小脚本启动它。

### 1. 选一种安装方式

| 你的情况 | 用哪个方式 | 一句话理由 |
|---|---|---|
| 有一台飞牛 NAS | [飞牛 fnOS](#6-方式五飞牛-fnos应用中心安装包) | 点几下装好，开机自启，手机随时访问 |
| 有 Docker（群晖/威联通/服务器/自己电脑） | [Docker](#5-方式四docker推荐-nas--服务器) | 一条命令，升级方便，数据不丢 |
| Windows 电脑，不想装任何东西 | [Windows](#2-方式一windows) | 解压即用 |
| Mac 电脑 | [macOS](#3-方式二macos) | 解压即用 |
| Linux 服务器 | [Linux](#4-方式三linux) | 解压即用，可配开机自启 |

下载渠道（五种方式都用这里的包）：

| 渠道 | 地址 |
|---|---|
| GitHub Releases（推荐） | <https://github.com/TechFunWay/contract/releases> —— 各平台压缩包、飞牛 `.fpk`、`docker-compose.yml` |
| Gitee 发行版 | <https://gitee.com/TechFunWay/contract/releases> —— 国内镜像，产物与 GitHub 一致 |
| Docker 镜像 | `docker pull techfunways/contract:latest`（amd64 / arm64 多平台） |
| 官网介绍页 | <https://techfunway.wycto.cn/fnapp/contract> |

**文件名怎么读**：`techfunway-contract-v<版本>-windows-amd64.zip`

- `windows` / `macos` / `linux` = 系统（`macos` 就是 macOS）
- `amd64` = Intel/AMD 的 64 位（绝大多数电脑）；`arm64` = ARM 64 位（Apple 芯片、部分 NAS）
- `.zip` 是 Windows 包，`.tar.gz` 是 macOS / Linux 包，`.fpk` 是飞牛安装包

### 2. 方式一：Windows

1. **下载** `techfunway-contract-v<版本>-windows-amd64.zip`。
2. **解压**：右键压缩包 → 解压到当前文件夹。**不要在压缩包里直接双击运行**，必须先解压。
   解压后目录里应该有这两样，**`contract.exe` 和 `www` 文件夹两个都不能少、不能分开**：

   ```
   techfunway-contract-v<版本>-windows-amd64\
   ├── contract.exe          ← 服务本体
   └── www\                ← 前端页面，缺了浏览器只会显示 404
   ```

3. **推荐：做一个启动脚本**（小白最稳，直接解决「双击没反应」）——
   在解压出来的目录里，右键 → 新建 → 文本文档 → 粘贴下面内容 → 保存 →
   把文件名连同扩展名改成 `启动.bat`（**扩展名一定要从 .txt 改成 .bat**）：

   ```bat
   @echo off
   cd /d "%~dp0"
   start "" http://localhost:8911
   contract.exe -data-dir .\data -web-dir .\www -log-console
   pause
   ```

   这五行的意思：`cd /d "%~dp0"` 切到脚本所在的文件夹；`start` 用默认浏览器打开网址；
   第四行启动服务（`-data-dir .\data` 把数据放同目录 `data` 文件夹，`-web-dir .\www` 指向前端目录，
   `-log-console` 让日志同时显示在窗口里，方便确认启动成功）；`pause` 让窗口在出错时不闪退。
4. **或者手动启动**：在解压目录的地址栏输入 `cmd` 回车，输入：

   ```bat
   contract.exe -data-dir .\data -web-dir .\www -log-console
   ```

   > 注意写 `contract.exe`，**不要写 `./contract.exe`**——`./` 是 Linux / macOS 的写法，Windows 命令行不认。
5. **成功的样子**：黑色窗口里出现类似下面这样一段，就说明启动成功了（浏览器也会自动打开）：

   ```
   ========================================
     contract v<版本>
   ========================================
     Data Dir:    ./data
     Database:    ./data/db/contract.db
     Web Dir:     ./www
     Upload Dir:  ./data/uploads
     Access URL:  http://localhost:8911
   ========================================
   ```

   > 如果没加 `-log-console`，窗口里可能什么都不显示（日志写在 `data\logs\` 里），但服务其实已经在跑了。
6. **关闭服务**：在那个黑色窗口按 `Ctrl + C`，或直接关掉窗口。
7. **让手机也能访问**：见下面[常见问题](#9-常见问题)里的「手机怎么访问」。

### 3. 方式二：macOS

1. **先看芯片**：苹果菜单 → 关于本机 → 「芯片」一栏。`Apple M1 / M2 / M3 / M4` 下载 `macos-arm64`；`Intel` 下载 `macos-amd64`。
2. **解压**：双击 `.tar.gz` 即自动解压出同名文件夹。
3. **第一次运行会被系统拦住**（应用未签名，属正常现象）：右键点 `contract` 文件 → 打开 → 再点「打开」。或用终端执行一次：`xattr -d com.apple.quarantine ./contract`。
4. **启动**：打开「终端」，`cd` 到解压出来的目录，执行：

   ```bash
   ./contract -data-dir ./data -web-dir ./www -log-console
   ```

   > 偷懒写法：在访达里把文件夹拖进终端窗口，会自动填好路径。`-log-console` 让启动日志显示在终端里，方便确认成功。
5. **打开使用**：浏览器访问 <http://localhost:8911>，先点「立即注册」建管理员账号。

### 4. 方式三：Linux

1. **看架构**：`uname -m` —— `x86_64` 用 `linux-amd64`，`aarch64` 用 `linux-arm64`。
2. **解压并赋权**：

   ```bash
   tar -xzf techfunway-contract-v<版本>-linux-amd64.tar.gz
   cd techfunway-contract-v<版本>-linux-amd64
   chmod +x contract      # 不写这步会报 Permission denied
   ```

3. **前台试跑**：`./contract -data-dir ./data -web-dir ./www`，浏览器能打开就说明没问题，`Ctrl + C` 停掉。
4. **后台常驻（systemd）**：新建 `/etc/systemd/system/contract.service`：

   ```ini
   [Unit]
   Description=合同管家 (contract)
   After=network.target

   [Service]
   Type=simple
   WorkingDirectory=/opt/contract
   ExecStart=/opt/contract/contract -data-dir /opt/contract/data -web-dir /opt/contract/www
   Restart=always
   RestartSec=3
   User=contract

   [Install]
   WantedBy=multi-user.target
   ```

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now contract
   sudo systemctl status contract      # 看是否 active (running)
   ```

5. **放行端口**：`sudo ufw allow 8911/tcp`（Debian/Ubuntu）或 `sudo firewall-cmd --add-port=8911/tcp --permanent && sudo firewall-cmd --reload`（CentOS/RHEL）。

### 5. 方式四：Docker（推荐 NAS / 服务器）

1. **先装 Docker**：Windows / macOS 装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)，Linux 用 `curl -fsSL https://get.docker.com | sh`。装完等托盘图标变绿，或 `docker info` 能正常输出再继续。
2. **推荐用 compose**：把发行版附件里的 `docker-compose.yml`（固定版本）或 `docker-compose.latest.yml`（自动更新）放进一个新建的空文件夹，在该文件夹里执行：

   ```bash
   docker compose pull          # 下载镜像（第一次用 / 升级时）
   docker compose up -d         # 启动
   docker compose logs -f       # 看日志，Ctrl+C 退出查看（不会停服务）
   docker compose down          # 停止（数据在旁边的 data 文件夹里，不会丢）
   ```

   这两个 compose 文件里每一行配置都有中文注释，照着改就行。**数据默认存在本文件旁边的 `data` 文件夹**（第一次 `up -d` 自动创建），里面是数据库、上传文件和日志；备份请连文件夹一起备。
   - 升级：换上新版 compose 文件后 `docker compose pull && docker compose up -d`，`data` 文件夹别删。
   - 彻底清空重来：`docker compose down`，再手动删除同级的 `data` 文件夹，然后 `docker compose up -d`。注意 `docker compose down -v` 不会删绑定文件夹，要手动删。
   - 旧版用的是 Docker 命名卷（名字以 `_contract-data` 结尾）：想保留旧数据，先 `docker volume ls | grep contract-data` 查卷名，再按 compose 文件头部的「旧版命名卷迁移」把旧卷内容复制到 `./data` 后启动。

3. **或者一条命令**（数据存在当前目录的 `data` 文件夹里）：

   ```bash
   docker run -d --name techfunway-contract \
     -p 8911:8911 \
     -v "$PWD/data:/app/data" \
     -e ENV=release -e DATA_DIR=/app/data \
     --restart unless-stopped \
     techfunways/contract:latest
   ```

4. **端口被占用**：改冒号**左边**的数字，例如 `-p 18911:8911`，然后访问 `http://localhost:18911`。改右边（容器内端口）会导致打不开，这是最常见的错误。
5. **数据在哪**：默认在 compose 文件旁边的 `data` 文件夹（一条命令启动时是当前目录的 `data`）。里面是数据库、上传文件和日志；**删容器不丢数据，删这个文件夹才丢**。

### 6. 方式五：飞牛 fnOS（应用中心安装包）

1. **看 CPU 架构**：飞牛「系统设置 → 关于」里看处理器。Intel / AMD 选 `x86`，ARM 选 `arm64`。
2. **下载** `techfunway-contract_v<版本>_x86.fpk` 或 `_arm64.fpk`。
3. **安装**：飞牛桌面 → 应用中心 → 右上角「手动安装」→ 选择下载的 `.fpk` → 等待完成。
4. **打开**：装好后桌面出现「合同管家」图标，点开即用。走飞牛统一网关，**不用记端口、不用自己输地址**。
5. **登录**：桌面网关入口支持「使用飞牛 NAS 登录」和应用账号密码；局域网 `http://<飞牛IP>:8911` 是独立直连入口，只支持应用账号密码注册登录，不暴露飞牛登录接口。
6. **数据位置**：存在飞牛的应用数据目录（`/vol1/@appdata/techfunway-contract/`），**卸载应用不会删数据**，重装 / 升级都不丢。

### 7. 启动参数逐项说明

用 `contract.exe -help`（macOS / Linux 用 `./contract -help`）可以随时看到全部参数。

| 参数 | 默认值 | 是干什么的 | 什么时候需要改 |
|---|---|---|---|
| `-port` | `8911` | 服务监听哪个端口，就是浏览器地址里 `:` 后面那个数字 | 端口被别的软件占用时改，例如 `-port 18911`，然后访问 `http://localhost:18911` |
| `-host` | 空（自动） | 直连端口监听地址。留空只绑本机 `127.0.0.1` 和本机各网卡的局域网 IPv4，**不监听 IPv6 全地址**（飞牛上架要求） | 一般不用改。只允许本机填 `127.0.0.1`；确实需要公网可达（全部 IPv4+IPv6，有暴露风险）填 `0.0.0.0`；飞牛包在「运行配置 → 监听地址」填 |
| `-data-dir` | `./data` | **所有数据都放这个文件夹**：数据库、上传的图片附件、日志 | 想把数据放到别的盘（如 NAS 存储空间、D 盘）时改 |
| `-web-dir` | `./`（新版会自动找 `./www`） | 前端页面文件所在目录。发行包前端在 `www/` 子目录，**建议一律显式写 `-web-dir ./www`**，避免打开 404 | 一般**照写 `./www`**；把 `www` 挪到别处才需要改 |
| `-upload-dir` | `<数据目录>/uploads` | 单独指定上传文件的存放位置 | 想把附件和数据库分开放（如附件放大容量盘）时改 |
| `-logmode` | `release` | 日志详细程度；`debug` 会打印每个请求 | 排查问题时临时改成 `debug`，平时别动 |
| `-rate-limit` | `20` | 未登录接口每分钟最多请求几次，防刷 | 内网自用嫌慢可以设 `0`（不限） |
| `-cors-origin` | `*` | 允许哪些网址跨域调用接口 | 只在做二次开发、前后端分离部署时需要改 |
| `-log-retention-days` | `30` | 日志保留几天，超期自动删 | 想留更久就改大；`0` = 永久保留 |
| `-log-console` | 关（`false`） | 日志是否同时打印到命令行窗口 | 想在窗口里直接看启动/运行日志时加这个开关 |
| `-device-type` | 空 | 只用于匿名统计里的「部署形态」标签（fnos/docker） | 一般不用管 |
| `-disable-stats` | 关 | 关闭匿名使用统计上报 | 不想上报任何数据时加这个开关 |
| `-fnos-app` | 关 | 以飞牛统一网关模式运行（走 Unix Socket） | **只在飞牛上由安装包自动加**，手动部署不要用 |
| `-gateway-socket` | 空 | 飞牛网关 Socket 路径（配合 `-fnos-app`） | 同上，飞牛安装包自动填 |
| `-gateway-prefix` | `/app/techfunway-contract` | 飞牛网关路径前缀（配合 `-fnos-app`） | 同上，一般不改 |
| `-gateway-web-dir` | 空（回退 `web-dir`） | 飞牛网关前缀版前端目录 | 飞牛安装包自动设置为 `ui/`，直连版前端放在 `www/` |
| `-reset-admin-password` | — | 把管理员密码重置为 `admin123` 后退出 | 忘记管理员密码时用，**用完记得登录改掉** |
| `-version` | — | 打印版本号后退出 | 想知道装的是哪个版本 |
| `-help` / `-h` | — | 打印全部参数说明后退出 | 忘了参数怎么写 |

**环境变量对照表**：同名环境变量优先级**高于**命令行参数（Docker 里就是靠它传参）。

| 环境变量 | 对应参数 | 说明 |
|---|---|---|
| `PORT` | `-port` | 监听端口 |
| `HOST` | `-host` | 监听地址；留空=本机回环 + 局域网 IPv4（不监听 IPv6 全地址），`0.0.0.0`=全部地址（含 IPv6，有暴露风险） |
| `DATA_DIR` | `-data-dir` | 数据目录 |
| `DB_PATH` | 无 | 直接指定数据库文件路径（默认 `<数据目录>/db/contract.db`） |
| `WEB_DIR` | `-web-dir` | 前端目录；设了就不再自动探测 |
| `ENV` | `-logmode` | `release` / `debug` |
| `RATE_LIMIT` | `-rate-limit` | 未登录接口限流 |
| `CORS_ORIGIN` | `-cors-origin` | 允许的跨域来源 |
| `LOG_RETENTION_DAYS` | `-log-retention-days` | 日志保留天数 |
| `LOG_CONSOLE` | `-log-console` | `true` / `false` |
| `DEVICE_TYPE` | `-device-type` | 部署形态标签 |
| `DISABLE_STATS` | `-disable-stats` | 设 `1` 或 `true` 关闭匿名统计上报 |

**常用组合示例**（每条都写明做了什么）：

```bat
:: Windows：换成 18911 端口，数据放 D 盘（避开系统盘）
contract.exe -port 18911 -data-dir D:\contract-data -web-dir .\www
```

```bash
# macOS / Linux：换端口 + 打开调试日志（排查问题时用）
./contract -port 18911 -data-dir ./data -web-dir ./www -logmode debug

# 只想知道版本
./contract -version
```

### 8. 数据存在哪、怎么备份、怎么升级

数据全部在 `-data-dir` 指定的目录里（默认 `./data`）：

```
data/
├── db/contract.db      ← 数据库（账号、业务数据、系统配置全在这）
├── uploads/          ← 上传的图片与附件
├── logs/             ← 运行日志
└── backups/          ← 应用内「备份」生成的快照
```

- **备份**：停服务后把整个 `data` 目录复制走即可；也可以在应用内「系统管理 → 备份」点一下生成快照，或把备份下载到本地（`.db` 文件）。
- **恢复**：应用内「系统管理 → 备份 → 恢复」可以从**本地上传**一个 `.db` 备份文件恢复，恢复前会自动做一次安全快照，失败不会改动现有数据。换电脑迁移就用这个。
- **升级**：替换掉 `contract`（Windows 是 `contract.exe`）与 `www` 目录（或 `docker compose pull && up -d`），**`data` 目录一个字都不要动**，重启后会自动迁移数据库结构，数据不会丢。

### 9. 常见问题

**① 双击 `contract.exe` 没反应 / 窗口一闪就没了**
→ 它是后台服务，不是桌面软件，双击不带界面。用 `启动.bat` 启动（里面带了 `-log-console`，窗口会显示启动日志）；想看报错就在该目录开命令行运行 `contract.exe -data-dir .\data -web-dir .\www -log-console`，窗口会停住并打印错误。

**② 能启动，但浏览器打开是 `404 page not found`（最常见）**
→ 几乎都是前端目录没找对：发行包前端放在 `www\` 子目录，而程序的 `-web-dir` 默认是 `./`（当前目录），在 `./` 下找不到 `index.html`，所以所有页面都 404。
**解决：启动命令显式带上 `-web-dir ./www`（Windows 写 `-web-dir .\www`）**，`启动.bat` 里也要带。新版程序已能自动探测 `./www`，但显式写最保险。别忘了 `www` 文件夹要和 `contract.exe` 放在同一级目录。

**③ 提示端口被占用（`address already in use` / `bind: address already in use`）**
→ 8911 被别的程序占了。换一个端口启动：`contract.exe -port 18911 -web-dir .\www`，然后访问 `http://localhost:18911`。

**④ 忘记管理员密码**
→ 在数据目录所在机器上执行 `contract.exe -reset-admin-password -data-dir .\data`，密码会被重置为 `admin123`，登录后请立刻改掉。

**⑤ 手机怎么访问**
→ 手机和电脑连**同一个 WiFi**，在手机浏览器打开 `http://<电脑的局域网IP>:8911`，例如 `http://192.168.1.10:8911`。查本机 IP：Windows 命令行输入 `ipconfig`，找「IPv4 地址」；macOS / Linux 用 `ifconfig` 或 `ip addr`。

**⑥ Windows 防火墙拦住 / 手机打不开**
→ 第一次启动时如果弹出「是否允许访问网络」，一定要点**允许**。已经点了拒绝的话，去「Windows 安全中心 → 防火墙和网络保护 → 允许应用通过防火墙」里把 `contract.exe` 勾上（专用网络即可）。

**⑦ 升级会不会丢数据**
→ 不会，只要不动 `data` 目录。升级只替换程序与前端文件。

## 快速开始

```bash
# 开发
cd server && go run .            # 后端 API（默认 :8911）
cd web && npm run dev            # 前端 Vite :3000（代理 /api 到后端）

# 生产构建（前端必须先于后端）
make build                       # 前端产物进 server/static/dist/，后端出 build/contract

# 冒烟测试
./scripts/smoke.sh

# 打包
make fnpack                      # 飞牛 fpk（appname: techfunway-contract）
make build-docker                # Docker 镜像（techfunways/contract）
```

首次访问注册的第一个用户成为管理员。

## 目录

```
contract/
├── docs/              需求规格说明书 / 概要设计 / 详细设计 / 测试计划
├── server/            Go 后端（模块 smallgo/server）
│   └── contract/      业务模块：模板、合同、渲染、清洗
├── web/               Vue 3 前端
├── fnpack/            飞牛打包配置
└── scripts/           构建 / 打包 / 冒烟脚本
```

## 设计文档

| 文档 | 内容 |
|---|---|
| [docs/01-需求规格说明书.md](docs/01-需求规格说明书.md) | 需求来源、功能与非功能需求 |
| [docs/02-概要设计.md](docs/02-概要设计.md) | 架构、模块划分、数据流 |
| [docs/03-详细设计.md](docs/03-详细设计.md) | 数据模型、渲染/清洗规则、API、前端组件 |
| [docs/04-测试计划与验收报告.md](docs/04-测试计划与验收报告.md) | 自动化用例与手工验收清单 |
