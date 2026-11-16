# 华农·智控温室监控系统

面向设施栽培场景的全栈温室监控平台，用于接入实际传感器 API、集中查看环境状态和设备在线情况，并为后续自主推理决策 Agent 提供数据导入与执行框架。

## 功能概览

- 单屏 Dashboard：环境指标、24 小时趋势、分区状态、系统健康度和异常提醒
- 传感器中心：按设备类别浏览，支持查看全部设备汇总和在线状态
- 智能体中心：按业务拆分六类专职智能体，分别提供环境调控、精准施肥、机器狗巡检、RGBD 表型鉴定、作物模型和农机问答工作区
- 全栈服务：React 前端通过 `/api` 访问 Go HTTP API，生产环境可由 Go 服务直接托管前端静态文件
- 品牌化界面：使用华中农业大学与华农智能体视觉资源，主题色为 `#09803a`

## 已覆盖设备

| 类别 | 型号/设备 |
| --- | --- |
| 空气环境 | 空气温湿度传感器 PH-WSD-2G、二氧化碳传感器 PH-CO2-2H、光照传感器 PH-GZ-1A |
| 作物冠层 | 叶面积温湿度传感器 PH-YMX-2K / SL-PH-YWS |
| 土壤环境 | 土壤温湿度、盐分、电导率传感器 PH-TRWS-3C |
| 气象监测 | 多功能气象站 PH-QX7 / QX1202G |
| 采集与控制 | 数据采集终端 PH-CJ-01、曙光网络 Sugon RI V1.0 控制器、GWB-6030H 工控机 |

## 技术栈

- 前端：React 19、TypeScript、Vite、Recharts、Lucide React
- 后端：Go 1.25 标准库 HTTP 服务
- 测试：Vitest、Go testing

## 项目结构

```text
greenhouseMonitoring/
├─ frontend/                 # React 前端
│  ├─ src/components/       # 布局与通用组件
│  ├─ src/pages/            # Dashboard、传感器、Agent 页面
│  └─ src/lib/              # API 与数据导入逻辑
├─ backend/                  # Go 后端
│  ├─ cmd/server/           # 服务入口
│  └─ internal/             # API、领域模型、存储和 Agent 引擎
└─ docs/                     # 设计与实施记录
```

## 本地开发

准备 Node.js 20+、npm 10+ 和 Go 1.25+，然后分别启动后端和前端。

终端 1：

```powershell
cd backend
go run ./cmd/server
```

终端 2：

```powershell
cd frontend
npm install
npm run dev
```

浏览器访问 <http://127.0.0.1:5173/>。Vite 会将 `/api` 请求代理到 `http://127.0.0.1:8080`。

## 生产构建与启动

```powershell
cd frontend
npm install
npm run build

cd ..\backend
go run ./cmd/server -frontend ..\frontend\dist
```

浏览器访问 <http://127.0.0.1:8080/>，此时 Go 服务同时提供 API 和前端静态资源。

## 制作免安装发布包

在项目根目录运行：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build-release.ps1
```

脚本会生成 `release/HuanongZhikong-Windows-x64.zip`。接收方无需安装 Node.js 或 Go，完整解压后双击 `start.bat` 即可运行。

## 测试与检查

```powershell
cd backend
go test ./...

cd ..\frontend
npm test -- --run
npm run typecheck
npm run build
```

## API

| 方法 | 地址 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 服务健康状态 |
| GET | `/api/dashboard` | 环境历史、分区、告警和系统健康度 |
| GET | `/api/sensors` | 传感器与控制设备目录 |
| GET | `/api/agent/runs` | Agent 运行历史 |
| POST | `/api/agent/runs` | 导入观测记录并执行推理 |

## 接入真实数据与 Agent

表型鉴定工作区提供 40 个真实测试样本，每个样本均配 RGB、深度图和四性状标注。“运行分析”按样本 ID 取回 GT，模拟输出株高、鲜重、叶面积和红果数，不调用模型权重。“研究成果”展示论文模型结构、该轮真实测试 R² 以及历史红果预测与实测散点，独立于模拟结果。

素材位于 `frontend/public/phenotype/`。维护者如需从原实验重建展示素材，可使用安装了 Pillow 的 Python 运行 `python scripts/export-phenotype-demo.py <番茄模型工程目录>`。脚本按样本文件名读取配对图像，核对逐样本计数与汇总 JSON，从同一次测试日志提取 R²；它不调用模型。深度预览按单图色阶映射，不表示跨样本的绝对距离。

当前环境控制智能体已连接后端的内存数据与确定性规则引擎，番茄表型鉴定展示离线案例，其余四类智能体为前端任务流和模型接口占位。接入真实项目时：

1. 在 `backend/internal/store` 中替换或扩展数据源，实现传感器 API、数据库或消息队列接入。
2. 实现 `backend/internal/agent` 中的 Agent 引擎边界，替换当前规则策略。
3. 保持现有 HTTP 请求与响应结构，即可继续复用前端页面和执行轨迹展示。

请勿将设备密钥、API Token 或生产环境配置提交到仓库；本地敏感配置应放在 `.env` 文件中。
