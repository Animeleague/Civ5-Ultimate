-- One non-constructible modifier in each city, never inherited on capture.
-- GreatWorkCount -1 excludes it from the ordinary BNW building list.
INSERT INTO BuildingClasses(Type,Description,DefaultBuilding)
VALUES ('BUILDINGCLASS_C5U_WAR_ECONOMY','War Economy','BUILDING_C5U_WAR_ECONOMY');
INSERT INTO Buildings(Type,BuildingClass,Description,Help,Cost,FaithCost,HurryCostModifier,GoldMaintenance,GreatWorkCount,NeverCapture,NukeImmune,MilitaryProductionModifier,CultureRateModifier,PortraitIndex,IconAtlas)
VALUES ('BUILDING_C5U_WAR_ECONOMY','BUILDINGCLASS_C5U_WAR_ECONOMY','War Economy','Military production +25%, science and culture -25%.',-1,-1,-1,0,-1,1,1,25,-25,0,'BW_ATLAS_1');
INSERT INTO Building_YieldModifiers(BuildingType,YieldType,Yield)
VALUES ('BUILDING_C5U_WAR_ECONOMY','YIELD_SCIENCE',-25);
