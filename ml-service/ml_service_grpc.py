from __future__ import annotations

import math
from concurrent import futures
from pathlib import Path
from typing import Any

import grpc
import numpy as np
import pandas as pd
from catboost import CatBoostClassifier
from pydantic import BaseModel, ConfigDict, Field, field_validator

from scoring_core import (
    probability_to_score,
    score_to_risk_category,
    risk_category_to_preliminary_decision,
)

import ml_pb2
import ml_pb2_grpc


ARTIFACTS_DIR = Path("./artifacts")
MODEL_PATH = ARTIFACTS_DIR / "catboost_prod_like.cbm"
FEATURES_PATH = ARTIFACTS_DIR / "selected_prod_features.csv"

SCORE_MIN = 0
SCORE_MAX = 900
OFFSET = 600
FACTOR = 50
EMPLOYMENT_DAYS_UNKNOWN = 365243


class PredictRequestModel(BaseModel):
    model_config = ConfigDict(extra="forbid")

    age_days: float = Field(..., description="Возраст в днях")
    monthly_income: float = Field(..., ge=0)
    employment_type: str = Field(..., min_length=1)
    employment_days: float = Field(..., description="Стаж в днях")
    education_level: str = Field(..., min_length=1)
    family_status: str = Field(..., min_length=1)

    credit_amount: float = Field(..., gt=0)
    monthly_payment: float = Field(..., ge=0)
    goods_price: float = Field(..., ge=0)

    bureau_loans_count: float = Field(..., ge=0)
    bureau_active_loans: float = Field(..., ge=0)
    bureau_total_credit_sum: float = Field(..., ge=0)
    bureau_total_debt: float = Field(..., ge=0)
    bureau_total_overdue: float = Field(..., ge=0)

    @field_validator("bureau_active_loans")
    @classmethod
    def active_loans_cannot_exceed_total(cls, v: float, info):
        total = info.data.get("bureau_loans_count")
        if total is not None and v > total:
            raise ValueError("bureau_active_loans cannot exceed bureau_loans_count")
        return v

    @field_validator("monthly_payment")
    @classmethod
    def payment_should_not_exceed_credit(cls, v: float, info):
        credit_amount = info.data.get("credit_amount")
        if credit_amount is not None and v > credit_amount:
            raise ValueError("monthly_payment cannot exceed credit_amount")
        return v


class ModelArtifacts:
    def __init__(self) -> None:
        self.model = self._load_model()
        self.selected_features = self._load_features()

    @staticmethod
    def _load_model() -> CatBoostClassifier:
        if not MODEL_PATH.exists():
            raise FileNotFoundError(f"Model not found: {MODEL_PATH}")

        model = CatBoostClassifier()
        model.load_model(str(MODEL_PATH))
        return model

    @staticmethod
    def _load_features() -> list[str]:
        if not FEATURES_PATH.exists():
            raise FileNotFoundError(f"Features file not found: {FEATURES_PATH}")

        return pd.read_csv(FEATURES_PATH)["feature"].tolist()


artifacts = ModelArtifacts()


def probability_to_score(probability: float) -> int:
    eps = 1e-6
    p = max(eps, min(1 - eps, probability))
    odds = p / (1 - p)
    raw_score = OFFSET - FACTOR * math.log(odds)
    score = round(raw_score)
    return max(SCORE_MIN, min(SCORE_MAX, score))


def score_to_risk_category(score: int) -> str:
    if score >= 700:
        return "LOW"
    if score >= 600:
        return "MEDIUM"
    return "HIGH"


def risk_category_to_preliminary_decision(risk: str) -> str:
    if risk == "LOW":
        return "APPROVED"
    if risk == "MEDIUM":
        return "MANUAL_REVIEW"
    return "REJECTED"


def add_derived_features(data: dict[str, Any]) -> dict[str, Any]:
    result = dict(data)

    if float(result["employment_days"]) == EMPLOYMENT_DAYS_UNKNOWN:
        result["employment_days"] = 0.0

    income = float(result["monthly_income"])
    credit = float(result["credit_amount"])
    payment = float(result["monthly_payment"])
    goods_price = float(result["goods_price"])
    bureau_total_debt = float(result["bureau_total_debt"])
    bureau_total_overdue = float(result["bureau_total_overdue"])
    bureau_total_credit_sum = float(result["bureau_total_credit_sum"])

    result["credit_to_income"] = credit / income if income > 0 else 0.0
    result["payment_to_income"] = payment / income if income > 0 else 0.0
    result["bureau_debt_to_credit_ratio"] = (
        bureau_total_debt / bureau_total_credit_sum if bureau_total_credit_sum > 0 else 0.0
    )

    result["log_monthly_income"] = float(np.log1p(max(income, 0.0)))
    result["log_credit_amount"] = float(np.log1p(max(credit, 0.0)))
    result["log_monthly_payment"] = float(np.log1p(max(payment, 0.0)))
    result["log_goods_price"] = float(np.log1p(max(goods_price, 0.0)))
    result["log_bureau_total_debt"] = float(np.log1p(max(bureau_total_debt, 0.0)))
    result["log_bureau_total_overdue"] = float(np.log1p(max(bureau_total_overdue, 0.0)))

    return result


def build_model_input(payload: PredictRequestModel) -> pd.DataFrame:
    raw = payload.model_dump()
    prepared = add_derived_features(raw)

    missing_features = [f for f in artifacts.selected_features if f not in prepared]
    if missing_features:
        raise ValueError(f"Missing required model features: {missing_features}")

    row = {feature: prepared[feature] for feature in artifacts.selected_features}
    return pd.DataFrame([row])


def predict_credit_score(payload: PredictRequestModel) -> dict[str, Any]:
    x = build_model_input(payload)
    default_probability = float(artifacts.model.predict_proba(x)[:, 1][0])

    score = probability_to_score(default_probability)
    risk_category = score_to_risk_category(score)
    preliminary_decision = risk_category_to_preliminary_decision(risk_category)

    return {
        "default_probability": round(default_probability, 6),
        "score": score,
        "risk_category": risk_category,
        "preliminary_decision": preliminary_decision,
    }


class MLServiceServicer(ml_pb2_grpc.MLServiceServicer):
    def Predict(self, request, context):
        try:
            payload = PredictRequestModel(
                age_days=request.age_days,
                monthly_income=request.monthly_income,
                employment_type=request.employment_type,
                employment_days=request.employment_days,
                education_level=request.education_level,
                family_status=request.family_status,
                credit_amount=request.credit_amount,
                monthly_payment=request.monthly_payment,
                goods_price=request.goods_price,
                bureau_loans_count=request.bureau_loans_count,
                bureau_active_loans=request.bureau_active_loans,
                bureau_total_credit_sum=request.bureau_total_credit_sum,
                bureau_total_debt=request.bureau_total_debt,
                bureau_total_overdue=request.bureau_total_overdue,
            )

            result = predict_credit_score(payload)

            return ml_pb2.PredictResponse(
                default_probability=result["default_probability"],
                score=result["score"],
                risk_category=result["risk_category"],
                preliminary_decision=result["preliminary_decision"],
            )
        except ValueError as exc:
            context.set_code(grpc.StatusCode.INVALID_ARGUMENT)
            context.set_details(str(exc))
            return ml_pb2.PredictResponse()
        except Exception as exc:
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(f"Internal ML service error: {exc}")
            return ml_pb2.PredictResponse()

    def Health(self, request, context):
        return ml_pb2.HealthResponse(
            status="ok",
            model_loaded=True,
            features_count=len(artifacts.selected_features),
        )


def serve() -> None:
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    ml_pb2_grpc.add_MLServiceServicer_to_server(MLServiceServicer(), server)

    server.add_insecure_port("[::]:50052")
    server.start()

    print("ML gRPC service started on port 50052")
    server.wait_for_termination()


if __name__ == "__main__":
    serve()

    ##python ml_service_grpc.py