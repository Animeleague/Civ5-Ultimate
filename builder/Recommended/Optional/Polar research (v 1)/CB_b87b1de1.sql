INSERT INTO Building_TerrainYieldChanges (BuildingType,TerrainType,YieldType,Yield) SELECT Type,'TERRAIN_SNOW','YIELD_SCIENCE',2 FROM Buildings WHERE BuildingClass='BUILDINGCLASS_LABORATORY';
