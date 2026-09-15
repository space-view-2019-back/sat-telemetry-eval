# 遥测数据智能分析服务

提供基于AI的卫星遥测数据异常检测、参数分类、LightGBM 时序预测等高级分析功能。

## 项目结构

```
telemetry-analysis-service/
├── app/                              # 应用层
│   ├── main.py                       # FastAPI 入口
│   └── api/                          # API 路由层
│       ├── anomaly_detection.py      # 智能异常检测 API
│       ├── param_classifier.py       # 参数分类 API
│       └── lgbm_predictor.py         # LightGBM 预测 API
├── algorithms/                       # 算法层
│   ├── anomaly_detectors/            # 异常检测算法
│   │   ├── base.py                   # 基础定义（枚举、抽象基类）
│   │   ├── three_sigma.py            # 3-Sigma 检测器
│   │   ├── iqr.py                    # IQR 检测器
│   │   ├── mad.py                    # MAD 检测器
│   │   └── toolkit.py                # 算法工具包
│   ├── classifier.py                 # 参数分类器
│   ├── selector.py                   # 智能算法选择器
│   └── lgbm_feature_engineer.py      # LightGBM 时序特征工程
├── infrastructure/                   # 基础设施层
│   └── config.py                     # 配置管理
├── models/                           # 数据模型
│   ├── b_param.py                    # 参数模型
│   └── lgbm/                         # LightGBM 模型文件目录
│       └── {satelite_serialnum}/{param_code}.lgb.txt
├── schemas/                          # DTO/Schema 层
│   ├── satellite_telemetry.py        # 卫星遥测 DTO
│   ├── b_param_data.py               # 遥测参数数据
│   ├── anomaly_detection.py          # 异常检测结果
│   ├── analysis_results.py           # 分析结果（健康状态/错误计数/时间类）
│   ├── prophet_prediction.py         # Prophet 预测结果
│   ├── three_sigma_prediction.py     # 3-Sigma 结果
│   └── lgbm_schemas.py               # LightGBM 预测请求/响应模型
├── services/                         # 业务服务层
│   ├── prophet_anomaly_detector.py   # Prophet 异常检测（未挂载路由，保留）
│   └── lgbm_service.py               # LightGBM 模型加载/缓存/推理
├── scripts/                          # 独立脚本（不属于服务）
│   └── offline_train.py              # LightGBM 离线训练脚本
├── utils/                            # 通用工具
├── tests/                            # 测试层
│   ├── test_param_classifier.py
│   ├── test_smart_anomaly_detection.py
│   ├── test_lgbm_feature_engineer.py
│   └── test_lgbm_service.py
├── configs/                          # 配置文件
├── main.py                           # 启动入口
├── pyproject.toml
└── README.md
```

## LightGBM 预测功能

服务加载离线训练好的 LightGBM 模型，对外部传入的最近 N 个观测值做多步预测。
服务无状态：不存数据、不连数据库，只读本地模型文件（懒加载 + 内存缓存）。

### 模型文件规范

```
models/lgbm/{satelite_serialnum}/{param_code}.lgb.txt
# 示例：models/lgbm/1245705/JG0001.lgb.txt
```

- 目录名 = 卫星编号（`G_SATELITE.SATELITE_SERIALNUM`，即帧头 starCode），纯数字，非数字目录会被服务忽略
- 文件名 = 参数编码（`B_PARAM.PARA_CODE`，如 `JG0001`）+ `.lgb.txt` 后缀
- 格式为 LightGBM 原生文本格式，由 `scripts/offline_train.py` 离线训练产出

### 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/analysis-hub/lgbm/predict` | 多步预测（需最近 >= 20 个观测值） |
| GET  | `/analysis-hub/lgbm/models`  | 当前可用模型清单（调试用） |

预测请求示例：

```json
{
  "satelite_serialnum": 1245705,
  "param_code": "JG0001",
  "values": [23.1, 23.4, 23.8, ...],
  "steps": 30
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `satelite_serialnum` | int (bigint) | 卫星编号，对应 `G_SATELITE.SATELITE_SERIALNUM` |
| `param_code` | string | 参数编码，对应 `B_PARAM.PARA_CODE`，即模型文件名 |
| `values` | float[] | 最近 N 个观测值（N >= 20，时间正序） |
| `steps` | int | 预测未来步数，默认 30（1~200） |

业务错误码：`40401` 模型不存在 / `40001` 数据点不足 / `40002` 参数错误 / `50001` 推理异常。

### 离线训练

```bash
# 生成演示数据（测试用）
python scripts/offline_train.py --gen-demo-csv data/demo.csv

# 单文件训练（卫星编号 1245705，参数编码 JG0001）
python scripts/offline_train.py --satelite-serialnum 1245705 --param-code JG0001 \
    --csv data/demo.csv --output models/lgbm/1245705/JG0001.lgb.txt

# 批量训练（目录下每个 {param_code}.csv 训练一个模型）
python scripts/offline_train.py --satelite-serialnum 1245705 \
    --csv-dir data/sat_1245705/ --output-dir models/lgbm/1245705/
```

CSV 格式：两列 `satellite_time,param_value`，时间列用于排序。
训练完成后输出 RMSE / MAE / R² 指标，R² < 0.7 时打印警告。

## 安装与运行

### 1. 安装 UV

如果您的系统中还未安装 `uv`，请执行以下命令进行安装：

```powershell
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"
```

### 2. 激活虚拟环境

项目根目录下已包含 `.venv` 虚拟环境，请根据您的终端选择相应的命令激活：

- **Windows (PowerShell):**
  ```powershell
  .venv\Scripts\Activate.ps1
  ```
- **Windows (CMD):**
  ```cmd
  .venv\Scripts\activate.bat
  ```

### 3. 同步依赖

激活虚拟环境后，执行以下命令来安装项目所需的所有依赖：

```shell
uv sync
```

### 4. 运行程序

完成依赖安装后，可以通过以下命令启动应用：

```shell
uv run python main.py
```

或者，在您偏好的 IDE (如 VSCode, PyCharm) 中打开项目，并确保解释器已设置为项目根目录下的 `.venv` 环境。之后直接运行 `main.py` 文件即可。
