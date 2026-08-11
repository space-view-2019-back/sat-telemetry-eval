"""
应用程序主入口
"""
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from app.api import param_classifier, anomaly_detection, lgbm_predictor

# 创建 FastAPI 应用实例
app = FastAPI(
    title="遥测数据智能分析服务",
    description="提供基于AI的卫星遥测数据异常检测、参数分类等高级分析功能。",
    version="1.0.0",
)

# 包含参数分类功能的路由
app.include_router(param_classifier.router, prefix="/analysis-hub")
# 包含智能异常检测功能的路由
app.include_router(anomaly_detection.router, prefix="/analysis-hub")
# 包含 LightGBM 预测功能的路由（最终路径：POST /analysis-hub/lgbm/predict）
app.include_router(lgbm_predictor.router, prefix="/analysis-hub")


@app.exception_handler(RequestValidationError)
async def lgbm_validation_handler(request: Request, exc: RequestValidationError):
    """
    仅对 /lgbm/ 接口：将 Pydantic 校验失败转为统一业务错误码
    （40001 数据点不足 / 40002 参数错误）；其他接口保持 FastAPI 默认 422 行为。
    """
    if request.url.path.startswith("/analysis-hub/lgbm"):
        errors = exc.errors()
        is_values_too_short = any(
            err.get("loc", [None])[-1] == "values" and err.get("type") == "too_short"
            for err in errors
        )
        code = 40001 if is_values_too_short else 40002
        return JSONResponse(
            status_code=200,
            content={"code": code, "message": f"请求参数校验失败: {errors}", "data": None},
        )
    return JSONResponse(
        status_code=422,
        content={"detail": exc.errors()},
    )


@app.get("/", tags=["根路径"])
def read_root():
    """根路径，返回欢迎信息。"""
    return {"message": "欢迎使用遥测数据智能分析服务"}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="localhost", port=8000)
