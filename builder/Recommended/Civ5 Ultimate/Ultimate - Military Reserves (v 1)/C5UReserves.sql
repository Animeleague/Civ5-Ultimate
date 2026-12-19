-- DLL-VMC 92. Native order event, and exclude dummy policies from score and culture.
UPDATE CustomModOptions SET Value=1 WHERE Name IN ('EVENTS_COMMAND','BUGFIX_DUMMY_POLICIES','EVENTS_BATTLES','EVENTS_BATTLES_DAMAGE');
INSERT INTO UnitPromotions (Type,Description,Help,CannotBeChosen,LostWithUpgrade,OnlyDefensive,ExtraAttacks,DefenseMod,PortraitIndex,IconAtlas,OrderPriority)
VALUES ('PROMOTION_C5U_RESERVE','Military Reserves','35% upkeep in reserve. Full upkeep while mobilising. Cannot move or attack. Takes double combat damage.',1,1,1,-4,0,26,'PROMOTION_ATLAS',99);
-- Binary count of additional maintenance exemptions, never grants culture.
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_0','Military Reserves','Reserve upkeep exemption',1,1,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_1','Military Reserves','Reserve upkeep exemption',1,2,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_2','Military Reserves','Reserve upkeep exemption',1,4,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_3','Military Reserves','Reserve upkeep exemption',1,8,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_4','Military Reserves','Reserve upkeep exemption',1,16,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_5','Military Reserves','Reserve upkeep exemption',1,32,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_6','Military Reserves','Reserve upkeep exemption',1,64,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_7','Military Reserves','Reserve upkeep exemption',1,128,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_8','Military Reserves','Reserve upkeep exemption',1,256,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_9','Military Reserves','Reserve upkeep exemption',1,512,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_10','Military Reserves','Reserve upkeep exemption',1,1024,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_11','Military Reserves','Reserve upkeep exemption',1,2048,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_12','Military Reserves','Reserve upkeep exemption',1,4096,24,'POLICY_ATLAS','POLICY_A_ATLAS');
INSERT INTO Policies (Type,Description,Help,Dummy,BaseFreeUnits,PortraitIndex,IconAtlas,IconAtlasAchieved)
VALUES ('POLICY_C5U_RESERVE_13','Military Reserves','Reserve upkeep exemption',1,8192,24,'POLICY_ATLAS','POLICY_A_ATLAS');
