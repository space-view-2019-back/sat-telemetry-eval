"""
LightGBM 模型服务：加载、缓存、推理

设计要点：
- 懒加载：首次请求时才加载模型文件，不在启动时全部加载
- 内存缓存：加载后常驻内存（LightGBM 模型很小，几十KB）
- 线程安全：LightGBM predict() 本身线程安全；缓存 dict 读取受 GIL 保护
- 无锁设计：最坏情况两个线程同时加载同一模型，多加载一次，不影响正确性
"""
from __future__ import annotations

from pathlib import Path

import lightgbm as lgb

from algorithms.lgbm_feature_engineer import LgbmFeatureEngineer


class ModelNotFoundError(Exception):
    """模型文件不存在（卫星/参数未训练）"""


class LgbmModelService:
    """LightGBM 模型管理：加载、缓存、推理"""

    def __init__(self, model_root: str = "models/lgbm"):
        self.model_root = Path(model_root)
        self._cache: dict[str, lgb.Booster] = {}  # key = "serialnum/param_code"
        self.feature_engineer = LgbmFeatureEngineer()

    def _model_key(self, satelite_serialnum: int, param_code: str) -> str:
        return f"{satelite_serialnum}/{param_code}"

    def _model_path(self, satelite_serialnum: int, param_code: str) -> Path:
        return self.model_root / str(satelite_serialnum) / f"{param_code}.lgb.txt"

    def get_model(self, satelite_serialnum: int, param_code: str) -> lgb.Booster:
        """获取模型，优先从缓存取，缓存没有则从文件加载"""
        key = self._model_key(satelite_serialnum, param_code)
        if key not in self._cache:
            path = self._model_path(satelite_serialnum, param_code)
            if not path.exists():
                raise ModelNotFoundError(f"模型文件不存在: {path}")
            self._cache[key] = lgb.Booster(model_file=str(path))
        return self._cache[key]

    def predict(
        self,
        satelite_serialnum: int,
        param_code: str,
        values: list[float],
        steps: int = 30,
    ) -> dict:
        """
        多步预测（自回归）：
        1. 用最近 20 个值构造特征 → 预测第 1 步
        2. 将预测值追加到序列 → 预测第 2 步
        3. 重复直到 steps 步
        """
        model = self.get_model(satelite_serialnum, param_code)
        series = list(values)
        predictions: list[float] = []

        for _ in range(steps):
            features = self.feature_engineer.build_predict_features(series)
            if features is None:
                break
            pred = float(model.predict([features])[0])
            predictions.append(pred)
            series.append(pred)

        return {
            "satelite_serialnum": satelite_serialnum,
            "param_code": param_code,
            "current_value": values[-1],
            "predictions": predictions,
            "prediction_range": {
                "min": min(predictions) if predictions else None,
                "max": max(predictions) if predictions else None,
            },
            "model_file": self._model_path(satelite_serialnum, param_code).as_posix(),
        }

    def list_models(self) -> list[dict]:
        """扫描模型目录，返回所有可用模型清单"""
        models: list[dict] = []
        if not self.model_root.exists():
            return models

        for sat_dir in sorted(self.model_root.iterdir()):
            if not sat_dir.is_dir():
                continue
            try:
                serialnum = int(sat_dir.name)
            except ValueError:
                continue  # 目录名不符合卫星编号（纯数字）规范，跳过
            for model_file in sorted(sat_dir.glob("*.lgb.txt")):
                param_code = model_file.name.removesuffix(".lgb.txt")
                if not param_code:
                    continue  # 空文件名（仅 ".lgb.txt"），跳过
                key = self._model_key(serialnum, param_code)
                models.append(
                    {
                        "satelite_serialnum": serialnum,
                        "param_code": param_code,
                        "file": model_file.as_posix(),
                        "loaded": key in self._cache,
                    }
                )
        return models

    def reload_model(self, satelite_serialnum: int, param_code: str) -> None:
        """清除缓存，强制下次从文件重新加载（模型文件更新后调用）"""
        key = self._model_key(satelite_serialnum, param_code)
        self._cache.pop(key, None)
