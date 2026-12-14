-- Rolling back rounds would merge evidence slots; preserve the data instead.
DO $$ BEGIN RAISE EXCEPTION 'Follow-up visit history cannot be flattened safely; restore from backup for rollback'; END $$;
