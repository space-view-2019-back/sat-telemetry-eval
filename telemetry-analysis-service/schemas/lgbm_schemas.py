"""
LightGBM 预测接口请求/响应模型
"""
from pydantic import BaseModel, Field


class LgbmPredictRequest(BaseModel):
    satelite_serialnum: int = Field(
        ..., description="卫星编号，对应 G_SATELITE.SATELITE_SERIALNUM（帧头 starCode），对应模型子目录名"
    )
    param_code: str = Field(
        ..., pattern=r"^[A-Za-z0-9_-]+$",
        description="参数编码，对应 B_PARAM.PARA_CODE，对应模型文件名（不含 .lgb.txt 后缀）",
    )
    values: list[float] = Field(..., min_length=20, description="最近N个观测值（N>=20，时间正序）")
    steps: int = Field(default=30, ge=1, le=200, description="预测未来步数")


class PredictionRange(BaseModel):
    min: float | None = None
    max: float | None = None


class LgbmPredictData(BaseModel):
    satelite_serialnum: int
    param_code: str
    current_value: float
    predictions: list[float]
    prediction_range: PredictionRange
    model_file: str


class LgbmPredictResponse(BaseModel):
    code: int = 0
    message: str = "success"
    data: LgbmPredictData | None = None


class LgbmModelInfo(BaseModel):
    satelite_serialnum: int
    param_code: str
    file: str
    loaded: bool
