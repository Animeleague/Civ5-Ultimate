-- Use the DLL's existing permission hook, preserving normal razing orders.
UPDATE CustomModOptions SET Value=1 WHERE Name='EVENTS_CITY_RAZING';
