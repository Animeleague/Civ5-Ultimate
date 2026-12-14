-- VMC v92. Enable the Lua validation hook for unit orders.
UPDATE CustomModOptions SET Value=1 WHERE Name='EVENTS_COMMAND';
