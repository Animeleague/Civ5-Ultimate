INSERT INTO Building_ResourceYieldChanges (BuildingType,ResourceType,YieldType,Yield) SELECT Type,'RESOURCE_BISON','YIELD_FOOD',1 FROM Buildings WHERE BuildingClass='BUILDINGCLASS_GRANARY';
