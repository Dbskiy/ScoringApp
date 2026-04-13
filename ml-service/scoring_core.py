import math

SCORE_MIN = 0
SCORE_MAX = 900
OFFSET = 600
FACTOR = 50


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