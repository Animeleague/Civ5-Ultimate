-- Only expose the eligibility event. Keep vanilla automatic culture
-- processing and the original gold purchase path. No global tile prompts.
UPDATE CustomModOptions SET Value=1 WHERE Name='EVENTS_CITY_BORDERS';
