DROP TABLE IF EXISTS work_item_assignments;
DROP TRIGGER IF EXISTS trg_work_items_prevent_cycle ON work_items;
DROP FUNCTION IF EXISTS prevent_work_item_cycle();
DROP TABLE IF EXISTS work_items;
DROP TABLE IF EXISTS work_types;
