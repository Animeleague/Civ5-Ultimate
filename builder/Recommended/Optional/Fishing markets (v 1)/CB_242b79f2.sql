INSERT INTO Building_SeaResourceYieldChanges (BuildingType,YieldType,Yield) SELECT Type,'YIELD_GOLD',1 FROM Buildings WHERE BuildingClass='BUILDINGCLASS_LIGHTHOUSE';
