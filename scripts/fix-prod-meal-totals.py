#!/usr/bin/env python3
import json
import os
import sys
import urllib.error
import urllib.request
from typing import Any, Dict, List, Optional

BASE = os.environ.get("API_BASE", "https://calories.fittracker.store").rstrip("/")
EMAIL = os.environ.get("EMAIL", "")
PASSWORD = os.environ.get("PASSWORD", "")


def round1(v: float) -> float:
    return round(v * 10) / 10


def request(method: str, path: str, token: Optional[str] = None, body: Optional[Dict[str, Any]] = None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(f"{BASE}{path}", data=data, method=method)
    req.add_header("Accept", "application/json")
    if body is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    with urllib.request.urlopen(req, timeout=60) as resp:
        raw = resp.read().decode()
        return json.loads(raw) if raw else None


def looks_like_milk_drink(name: str) -> bool:
    n = name.lower()
    keys = ("лате", "latte", "еспресо", "espresso", "капуч", "cappuccino", "какао", "молоко")
    return any(k in n for k in keys)


def normalize_item(item: Dict[str, Any]) -> Dict[str, Any]:
    protein = round1(float(item.get("protein") or 0))
    fat = round1(float(item.get("fat") or 0))
    carbs = round1(float(item.get("carbs") or 0))
    weight = round1(float(item.get("weight_g") or 0))
    calories = round1(float(item.get("calories") or 0))
    if (
        looks_like_milk_drink(str(item.get("name") or ""))
        and protein == 0
        and fat == 0
        and carbs == 0
        and calories == 0
        and weight > 0
    ):
        protein = round1(weight * 0.034)
        fat = round1(weight * 0.036)
        carbs = round1(weight * 0.048)
    from_macros = protein * 4 + fat * 9 + carbs * 4
    calories = round1(from_macros) if from_macros > 0 else calories
    return {
        "name": item["name"],
        "weight_g": weight,
        "calories": calories,
        "protein": protein,
        "fat": fat,
        "carbs": carbs,
        "category": item["category"],
    }


def needs_fix(meal: Dict[str, Any], items: List[Dict[str, Any]]) -> bool:
    sum_c = sum(i["calories"] for i in items)
    sum_p = sum(i["protein"] for i in items)
    sum_f = sum(i["fat"] for i in items)
    sum_cb = sum(i["carbs"] for i in items)
    if abs(float(meal["total_calories"]) - sum_c) > 0.15:
        return True
    if abs(float(meal["total_protein"]) - sum_p) > 0.15:
        return True
    if abs(float(meal["total_fat"]) - sum_f) > 0.15:
        return True
    if abs(float(meal["total_carbs"]) - sum_cb) > 0.15:
        return True
    for old, new in zip(meal["items"], items):
        if abs(float(old["calories"]) - new["calories"]) > 0.15:
            return True
    return False


def main() -> int:
    if not EMAIL or not PASSWORD:
        print("Set EMAIL and PASSWORD env vars", file=sys.stderr)
        return 1

    auth = request("POST", "/api/auth/login", body={"email": EMAIL, "password": PASSWORD})
    token = auth["token"]
    meals_from = os.environ.get("FROM", "2025-01-01")
    meals_to = os.environ.get("TO", "2030-01-01")
    meals = request(
        "GET",
        f"/api/meals?from={meals_from}&to={meals_to}&limit=500",
        token=token,
    )["meals"]
    fixed = 0
    skipped = 0
    for meal in meals:
        items = [normalize_item(i) for i in meal["items"]]
        if not needs_fix(meal, items):
            skipped += 1
            continue
        request(
            "PATCH",
            f"/api/meals/{meal['id']}",
            token=token,
            body={"items": items, "created_at": meal["created_at"]},
        )
        fixed += 1
        print(f"fixed meal {meal['id']} ({meal['created_at'][:10]})")
    print(f"done fixed={fixed} skipped={skipped} total={len(meals)}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except urllib.error.HTTPError as err:
        print(err.read().decode(), file=sys.stderr)
        raise
