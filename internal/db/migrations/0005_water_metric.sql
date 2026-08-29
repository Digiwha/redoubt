ALTER TABLE water_items RENAME COLUMN gallons TO liters;
UPDATE water_items SET liters = liters * 3.78541;
