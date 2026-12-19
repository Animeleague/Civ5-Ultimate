INSERT INTO Building_ResourceYieldChanges (BuildingType,ResourceType,YieldType,Yield) SELECT Type,'RESOURCE_COPPER','YIELD_GOLD',2 FROM Buildings WHERE BuildingClass='BUILDINGCLASS_MINT';
