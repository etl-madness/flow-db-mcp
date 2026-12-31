-- Test schema configuration
-- This script tests that the ETL schema is accessible

USE PROTO;
GO

-- Check if ETL schema exists
IF EXISTS (SELECT schema_id FROM sys.schemas WHERE name = 'ETL')
BEGIN
    PRINT 'ETL schema exists'

    -- Try to select from pipeline_runs in ETL schema
    BEGIN TRY
        SELECT COUNT(*) as run_count FROM ETL.pipeline_runs
        PRINT 'Successfully queried ETL.pipeline_runs'
    END TRY
    BEGIN CATCH
        PRINT 'Error querying ETL.pipeline_runs: ' + ERROR_MESSAGE()
    END CATCH

    -- Try to select from pipeline_events in ETL schema
    BEGIN TRY
        SELECT COUNT(*) as event_count FROM ETL.pipeline_events
        PRINT 'Successfully queried ETL.pipeline_events'
    END TRY
    BEGIN CATCH
        PRINT 'Error querying ETL.pipeline_events: ' + ERROR_MESSAGE()
    END CATCH
END
ELSE
BEGIN
    PRINT 'ETL schema does not exist'
END
GO