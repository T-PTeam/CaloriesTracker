UPDATE meals m
SET
  total_calories = s.calories,
  total_protein = s.protein,
  total_fat = s.fat,
  total_carbs = s.carbs
FROM (
  SELECT
    meal_id,
    ROUND(SUM(calories)::numeric, 1) AS calories,
    ROUND(SUM(protein)::numeric, 1) AS protein,
    ROUND(SUM(fat)::numeric, 1) AS fat,
    ROUND(SUM(carbs)::numeric, 1) AS carbs
  FROM meal_items
  GROUP BY meal_id
) s
WHERE m.id = s.meal_id
  AND (
    ABS(m.total_calories - s.calories) > 0.05
    OR ABS(m.total_protein - s.protein) > 0.05
    OR ABS(m.total_fat - s.fat) > 0.05
    OR ABS(m.total_carbs - s.carbs) > 0.05
  );

UPDATE meal_items
SET calories = ROUND((protein * 4 + fat * 9 + carbs * 4)::numeric, 1)
WHERE (protein * 4 + fat * 9 + carbs * 4) > 0
  AND ABS(calories - (protein * 4 + fat * 9 + carbs * 4)) > 0.15;

UPDATE meals m
SET
  total_calories = s.calories,
  total_protein = s.protein,
  total_fat = s.fat,
  total_carbs = s.carbs
FROM (
  SELECT
    meal_id,
    ROUND(SUM(calories)::numeric, 1) AS calories,
    ROUND(SUM(protein)::numeric, 1) AS protein,
    ROUND(SUM(fat)::numeric, 1) AS fat,
    ROUND(SUM(carbs)::numeric, 1) AS carbs
  FROM meal_items
  GROUP BY meal_id
) s
WHERE m.id = s.meal_id;
