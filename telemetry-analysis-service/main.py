"""
启动入口 - 代理到 app.main
"""
from app.main import app

__all__ = ["app"]

if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=8002,
        reload=False,       # 关闭开发模式热重载
        workers=1,          # 单 worker 足够（低频调用）
        log_level="info",
    )
