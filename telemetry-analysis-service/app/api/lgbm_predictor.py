"""
LightGBM 预测接口路由

- POST /analysis-hub/lgbm/predict  多步预测
- GET  /analysis-hub/lgbm/models   模型清单（调试用）

错误码：
- 40401 模型文件不存在（卫星/参数未训练）
- 40001 values 数据点不足（< 20）
- 40002 请求参数缺失或格式错误
- 50001 推理过程异常
"""
from fastapi import APIRouter

from schemas.lgbm_schemas import LgbmPredictRequest, LgbmPredictResponse
from services.lgbm_service import LgbmModelService, ModelNotFoundError

router = APIRouter(prefix="/lgbm", tags=["LightGBM预测"])

# 服务实例（模块级单例）
lgbm_service = LgbmModelService(model_root="models/lgbm")


@router.post("/predict", response_model=LgbmPredictResponse)
def predict(req: LgbmPredictRequest):
    """加载本地 LightGBM 模型，对最近 N 个观测值做多步预测"""
    try:
        result = lgbm_service.predict(
            satelite_serialnum=req.satelite_serialnum,
            param_code=req.param_code,
            values=req.values,
            steps=req.steps,
        )
        return LgbmPredictResponse(code=0, message="success", data=result)
    except ModelNotFoundError as e:
        return LgbmPredictResponse(code=40401, message=str(e), data=None)
    except Exception as e:
        return LgbmPredictResponse(code=50001, message=f"推理异常: {e}", data=None)


@router.get("/models")
def list_models():
    """返回当前可用的模型清单，方便排查问题"""
    return {"models": lgbm_service.list_models()}
