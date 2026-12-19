-- Run with Lua 5.1 and C5UTerritory.lua as the first argument.
-- Two independent game contexts simulate the VMC shortlist and city rename events.
local src=assert(arg[1])
local function events()
    return setmetatable({},{__index=function(t,k)
        local cb
        local e=setmetatable({Add=function(f)cb=f end},{__call=function(_,...)if cb then return cb(...)end end})
        t[k]=e;return e
    end})
end
local function control()
    local a={hidden=false}
    function a:SetHide(x)self.hidden=x end
    function a:IsHidden()return self.hidden end
    function a:SetText(x)self.text=x end
    function a:SetDisabled(x)self.disabled=x end
    function a:SetToolTipString(x)self.tip=x end
    function a:SetSizeY(x)self.height=x end
    function a:RegisterCallback(_,f)self.click=f end
    function a:SetWorldPositionVal(x,y,z)self.x=x end
    function a:CalculateSize()end
    function a:CalculateInternalSize()end
    function a:ReprocessAnchoring()end
    return a
end
local function ret(n)return function()return n end end
local function game(id,net,save,noStack)
    local w={id=id,save=save or {},turn=5,tiles={},cities={},pins={},events=events(),ui=events(),pop=events(),errors={},stack=control(),fallback=control()}
    local p={IsTurnActive=function()return not w.done end,IsAlive=ret(true),IsHuman=ret(true),GetTeam=ret(0),
        GetCityByID=function(_,n)return w.cities[n]end,Cities=function()local j=-1;return function() j=j+1;return w.cities[j] end end}
    for j=0,15 do
        w.tiles[j]={owner=-1,GetOwner=function(t)return t.owner end,GetPlotCity=function(t)return t.city end,
            GetX=ret(j),GetY=ret(0),GetPlotIndex=ret(j),IsCity=function(t)return t.city~=nil end,GetCityPurchaseID=function(t)return t.claim end,
            IsRevealed=function(t,team)assert(team==0);return not t.fog end}
    end
    for j=0,1 do
        local x=2+10*j
        local city={level=2,name="TXT_KEY_CITY_"..j,GetID=ret(j),GetX=ret(x),GetY=ret(0),GetGameTurnFounded=ret(0),
            GetOwner=ret(0),IsPuppet=function(c)return c.puppet end,IsRazing=ret(false),IsResistance=ret(false),
            GetNameKey=function(c)return c.name end,SetName=function(c,n)c.name=n end,GetJONSCultureLevel=function(c)return c.level end}
        function city:GetBuyablePlotList()
            for i=0,15 do
                local t=w.tiles[i]
                if t.owner==-1 and math.abs(i-x)<=5 and not t.blocked and w.events.CityCanAcquirePlot(0,j,i,0) then return t end
            end
        end
        w.cities[j]=city
        w.tiles[x].city=city
        for n=x-1,x+1 do w.tiles[n].owner=0;w.tiles[n].claim=j end
    end
    w.sel=w.cities[0]
    w.highlight={}
    w.ui.SerialEventHexHighlight.Add(function(x,on)w.highlight[x]=on end)
    local env={ToHexFromGrid=function(x)return x end,Vector2=function(x)return x end,Vector4=ret(1),GameDefines={MAX_MAJOR_CIVS=3},Players={[0]=p,[2]={IsAlive=ret(true),IsHuman=ret(false)}},
        GameEvents=w.events,Events=w.ui,LuaEvents=w.pop,
        Controls={TileLayer=control(),Fallback=w.fallback},Mouse={eLClick=1},KeyEvents={KeyDown=1},Keys={VK_ESCAPE=27},
        Modding={OpenSaveData=ret({GetValue=function(k)return w.save[k]end,SetValue=function(k,v)w.save[k]=v end})},
        Game={GetGameTurn=function()return w.turn end,GetActivePlayer=ret(id),IsNetworkMultiPlayer=ret(net)},
        Network={SendRenameCity=function(n,s)w.msg=s;return true end},
        UI={GetHeadSelectedCity=function()return w.sel end,IsCityScreenUp=function()return not w.closed end,IsCityScreenViewingMode=ret(false),GetInterfaceMode=function()return w.mode end},
        Map={GetPlot=function(x)return w.tiles[x]end,GetPlotByIndex=function(x)return w.tiles[x]end,
             GetNumPlots=ret(16),PlotDistance=function(x,y,a,b)return math.abs(x-a)end,PlotDirection=function(x,y,d)if d<=1 then return w.tiles[x+2*d-1] end end},
        GridToWorld=function(x,y)return x,y,0 end,InterfaceModeTypes={INTERFACEMODE_PURCHASE_PLOT=4},
        ContextPtr={LookUpControl=function()if not noStack then return w.stack end end,
        BuildInstanceForControl=function(_,name,r,parent)
          if name=="C5UTileRow" then
             assert(parent==(noStack and w.fallback or w.stack))
             w.row=r;r.Row=control();r.Choose=control()
          else r.Pick=control();r.Symbol=control();r.Pin=control();table.insert(w.pins,r) end
        end,SetUpdate=function(_,fn)w.update=fn end,SetInputHandler=function(_,fn)w.key=fn end},
        print=function(s)if s:find("error")then w.errors[#w.errors+1]=s end end}
    local f=assert(loadfile(src));setfenv(f,setmetatable(env,{__index=_G}));f()
    function w:tick()self.update(0.3);assert(not self.errors[1],self.errors[1])end
    function w:pin(x)for _,slot in ipairs(self.pins)do if not slot.Pin.hidden and slot.Pin.x==x then return slot end end end
    function w:echo(s)self.cities[0].name=s;self:tick();assert(self.cities[0].name=="TXT_KEY_CITY_0")end
    w:tick()
    return w
end
local k="C5UTE1_0_0_2_0_0"
local function ready(w)
    assert(not w.row.Row.hidden and not w.row.Choose.hidden and not w.row.Choose.disabled)
    assert(w.row.Choose.text=="Choose next tile")
end
local w=game(0,false)
ready(w)
assert(not next(w.save) and w.events.CityCanAcquirePlot(2,0,6,0))
w.sel.level=3
assert(w.sel:GetBuyablePlotList():GetX()==0)
w.events.CityBoughtPlot(0,0,0,0,false,true)
assert(not next(w.save))
w=game(0,false)
w.row.Choose.click()
assert(w:pin(0) and w:pin(4) and not w:pin(5) and not next(w.save))
assert(w.key(1,27));assert(not w:pin(0));ready(w)
w.row.Choose.click();w.row.Choose.click();ready(w)
assert(not next(w.save))
print("PASS direct picker, AI, default automatic growth, Escape and cancellation without writes")
w.row.Choose.click()
w.tiles[4].fog=true;w:tick();assert(not w:pin(4));w.tiles[4].fog=false;w:tick()
w.tiles[4].blocked=true;w:pin(4).Pick.click();assert(not w.save[k])
w.tiles[4].blocked=false;w:pin(4).Pick.click();assert(w.save[k]=="4:2:1")
assert(w.row.Choose.text=="Change next tile" and w:pin(4).Pick.hidden and not w:pin(0))
assert(w.highlight[4] and not w.highlight[0])
w.highlight[4]=false;w.ui.SerialEventCityHexHighlightDirty();w:tick();assert(w.highlight[4])
w.sel=w.cities[1];w:tick();ready(w);assert(not w:pin(4))
print("PASS visibility, native veto, direct choice, highlight, redraw and city isolation")
w=game(0,false,w.save)
assert(w:pin(4) and w.row.Choose.text=="Change next tile")
local c=w.sel
assert(c:GetBuyablePlotList():GetX()==0)
w.events.CityBoughtPlot(0,0,0,0,true,false);assert(w.save[k]=="4:2:1")
c.level=3
assert(c:GetBuyablePlotList():GetX()==4)
w.tiles[4].owner=1;assert(c:GetBuyablePlotList():GetX()==0)
w.tiles[4].owner=-1;w.tiles[3].claim=1;assert(c:GetBuyablePlotList():GetX()==0)
w.tiles[3].claim=0;w.tiles[4].owner=0
w.events.CityBoughtPlot(0,0,4,0,false,true);assert(w.save[k]=="-2:-1:2")
w:tick();ready(w);assert(not w:pin(4))
c.level=4;assert(c:GetBuyablePlotList():GetX()==0)
print("PASS save and reload, gold purchase, automatic fallback, one expansion only and reset")
for _,n in ipairs({-1,-2}) do
    w=game(0,false,{[k]=n..":-1:12"})
    ready(w);w.row.Choose.click();w:pin(4).Pick.click();assert(w.save[k]=="4:2:13")
end
w=game(0,false,{[k]="4:2:9"})
assert(w:pin(4) and w.row.Choose.text=="Change next tile")
w.sel.level=3;assert(w.sel:GetBuyablePlotList():GetX()==4)
print("PASS Test 5 saves with old checked, unchecked and pending tile states")
w=game(0,false,{[k]="4:2:9"})
w.row.Choose.click();assert(w.key(1,27));assert(w.save[k]=="4:2:9")
w.row.Choose.click();w:pin(0).Pick.click();assert(w.save[k]=="0:2:10")
assert(w.highlight[0] and not w.highlight[4])
w.row.Choose.click();w:pin(0).Pick.click();assert(w.save[k]=="-2:-1:11")
ready(w);assert(not w:pin(0))
w.row.Choose.click();w.mode=4;w:tick();assert(w.row.Row.hidden and not w:pin(0))
w.mode=0;w:tick();w.pop.C5UCityDialog("C5EP1",true);assert(w.row.Row.hidden)
w.pop.C5UCityDialog("C5EP1",false);w:tick();ready(w)
w.row.Choose.click();w:pin(4).Pick.click()
w.events.CityCaptureComplete(1,false,2,0,0);w:tick();ready(w)
w.done=true;w:tick();assert(w.row.Row.hidden)
w=game(0,false,nil,true);assert(not w.fallback.hidden);ready(w);w.closed=true;w:tick();assert(w.fallback.hidden)
print("PASS change, plot zero, green X, purchase, other dialogs, capture, inactive player and fallback")
local a,b=game(0,true),game(1,true)
a.row.Choose.click();assert(not a.msg and not next(a.save))
a:pin(4).Pick.click();local first=assert(a.msg);assert(not a.save[k])
a:echo(first);b:echo(first);assert(a.save[k]=="4:2:1" and a.save[k]==b.save[k])
a.row.Choose.click();a:pin(0).Pick.click();local second=a.msg;a:echo(second);b:echo(second)
assert(a.save[k]=="0:2:2" and a.save[k]==b.save[k])
a.row.Choose.click();a:pin(0).Pick.click();local clear=a.msg;a:echo(clear);b:echo(clear)
assert(a.save[k]=="-2:-1:3" and a.save[k]==b.save[k]);ready(a)
a.row.Choose.click();a:pin(4).Pick.click();a:echo(a.msg);b:echo(a.msg)
a:echo(first);b:echo(second);assert(a.save[k]=="4:2:4" and a.save[k]==b.save[k])
a.row.Choose.click();a:pin(0).Pick.click();a.turn=6;b.turn=6;a:echo(a.msg);b:echo(a.msg)
assert(a.save[k]=="4:2:4" and a.save[k]==b.save[k])
a.sel.level=3;b.sel.level=3
assert(b.sel:GetBuyablePlotList():GetX()==4 and a.sel:GetBuyablePlotList():GetX()==4)
for _,client in ipairs({a,b}) do
    client.tiles[4].owner=0
    client.events.CityBoughtPlot(0,0,4,0,false,true)
    client:tick()
end
assert(a.save[k]=="-2:-1:5" and a.save[k]==b.save[k])
print("PASS two simulated clients, select, replace, clear, duplicate and stale orders, matching growth and reset")
