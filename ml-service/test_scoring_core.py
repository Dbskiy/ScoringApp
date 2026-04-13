from scoring_core import (
    probability_to_score,
    score_to_risk_category,
    risk_category_to_preliminary_decision,
)


def test_probability_to_score():
    assert probability_to_score(0.5) == 600
    assert probability_to_score(0.01) > 600
    assert probability_to_score(0.99) < 600


def test_score_to_risk_category():
    assert score_to_risk_category(700) == "LOW"
    assert score_to_risk_category(650) == "MEDIUM"
    assert score_to_risk_category(599) == "HIGH"


def test_risk_category_to_preliminary_decision():
    assert risk_category_to_preliminary_decision("LOW") == "APPROVED"
    assert risk_category_to_preliminary_decision("MEDIUM") == "MANUAL_REVIEW"
    assert risk_category_to_preliminary_decision("HIGH") == "REJECTED"


def test_full_scoring_low_risk():
    probability = 0.01

    score = probability_to_score(probability)
    risk = score_to_risk_category(score)
    decision = risk_category_to_preliminary_decision(risk)

    assert score > 700
    assert risk == "LOW"
    assert decision == "APPROVED"


def test_full_scoring_medium_risk():
    probability = 0.3

    score = probability_to_score(probability)
    risk = score_to_risk_category(score)
    decision = risk_category_to_preliminary_decision(risk)

    assert 600 <= score < 700
    assert risk == "MEDIUM"
    assert decision == "MANUAL_REVIEW"


def test_full_scoring_high_risk():
    probability = 0.9

    score = probability_to_score(probability)
    risk = score_to_risk_category(score)
    decision = risk_category_to_preliminary_decision(risk)

    assert score < 600
    assert risk == "HIGH"
    assert decision == "REJECTED"