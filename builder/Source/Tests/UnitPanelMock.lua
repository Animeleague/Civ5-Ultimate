-- Test fixture for the Civ V UnitAction instance built by the three add-ins.
return function(e,g,list,menu)
 assert(menu=="Secondary" or menu=="Primary")
 local p={h=180,items={}}
 g.panel=p
 for _,ctrl in ipairs(list) do ctrl.hide=true end
 local s={h=152}
 g.stack=s;g.menu=menu
 function s:IsHidden()return g.folded==true end
 function p:active(n)return not self:IsHidden() and not s:IsHidden() and not self.items[n].hide end
 function s:GetSize()return {y=self.h} end
 function s:CalculateSize()
  self.h=152
  for _,c in ipairs(p.items) do if not c.hide then self.h=self.h+38 end end
 end
 function s:ReprocessAnchoring()end
 function p:IsHidden()return g.panelHidden or false end
 function p:GetSize()return {x=54,y=self.h} end
 function p:SetSizeVal(x,y)assert(x==54);self.h=y end
 function p:BuildInstanceForControl(kind,instance,parent)
  assert(kind=="UnitAction" and parent==s)
  local b=assert(list[#p.items+1],"Unexpected extra button")
  table.insert(p.items,b)
  function b:SetAlpha(v) self.alpha=v end
  function b:SetToolTipCallback(f)self.hover=f end
  function b:SetToolTipString(text) self.tip=text;self.text=text:match('%[COLOR_POSITIVE_TEXT%](.-)%[ENDCOLOR%]') end
  instance.UnitActionButton=b
  instance.UnitActionIcon={SetTexture=function(_,n)b.icon=n end,SetTextureOffsetVal=function(_,x,y)assert(x==0 and y==0)end}
 end
 function e.ContextPtr:LookUpControl(path)
  if g.unloaded then return end
  if path=="/InGame/WorldView/UnitPanel/"..menu.."Stack" then return s end
  if path=="/InGame/WorldView/UnitPanel/"..menu.."Stretchy" or path=="/InGame/WorldView/UnitPanel" then return p end
  error(path)
 end
 e.OptionsManager={GetSmallUIAssets=function()return g.small or false end}
 e.UIManager={IsPopupUp=function()return g.popup or false end}
 e.UI.IsTouchScreenEnabled=function()return false end
 e.Events.SerialEventGameMessagePopupShown={Add=function(f)g.popupOpened=f end}
 e.Events.SerialEventEnterCityScreen={Add=function(f)g.cityOpened=f end}
 local onclose
 e.LuaEvents={C5UCloseTradeAndReserves=setmetatable({Add=function(f)onclose=f end},{__call=function()onclose()end})}
 if g.standardTip then
  local function label()return {value='stale',SetText=function(self,v)self.value=v end} end
  g.tt={UnitActionText=label(),UnitActionHotKey=label(),UnitActionHelp=label(),UnitActionMouseover={
   DoAutoSize=function()end,GetSize=function()return {x=300,y=50}end,SetSizeVal=function(_,x,y)assert(x==350 and y==50)end}}
  e.TTManager={GetTypeControlTable=function(_,kind,t)assert(kind=='TypeUnitAction');for k,v in pairs(g.tt)do t[k]=v end end}
 end
end
