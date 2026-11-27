UPDATE meal_items
SET category = 'high_quality_protein'
WHERE category = 'micronutrient';

ALTER TABLE meal_items
    DROP CONSTRAINT IF EXISTS meal_items_category_check;

ALTER TABLE meal_items
    ADD CONSTRAINT meal_items_category_check
    CHECK (category IN (
        'high_quality_protein',
        'long_acting_carbs',
        'lipids',
        'fast_acting_carbs'
    ));
