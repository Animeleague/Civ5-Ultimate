INSERT INTO Building_FeatureYieldChanges (BuildingType,FeatureType,YieldType,Yield) SELECT Type,'FEATURE_FOREST','YIELD_PRODUCTION',1 FROM Buildings WHERE BuildingClass='BUILDINGCLASS_WORKSHOP';
