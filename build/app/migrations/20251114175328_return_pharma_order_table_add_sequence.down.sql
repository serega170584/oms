BEGIN;

DROP TRIGGER IF EXISTS add_sequence_return ON return_project_order;
DROP FUNCTION IF EXISTS add_return_suffix();
DROP SEQUENCE IF EXISTS ReturnOrderIDRefSequence;

COMMIT;
