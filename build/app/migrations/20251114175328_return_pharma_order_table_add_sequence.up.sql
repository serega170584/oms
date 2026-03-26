BEGIN;

CREATE SEQUENCE IF NOT EXISTS ReturnOrderIDRefSequence
    AS bigint
    START WITH 1
    INCREMENT BY 1;

CREATE OR REPLACE FUNCTION add_return_suffix()
RETURNS TRIGGER AS
$$
BEGIN
    NEW.id := NEW.id || nextval('ReturnOrderIDRefSequence');
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER add_sequence_return
    BEFORE INSERT
    ON return_project_order
    FOR EACH ROW
    EXECUTE FUNCTION add_return_suffix();

COMMIT;
