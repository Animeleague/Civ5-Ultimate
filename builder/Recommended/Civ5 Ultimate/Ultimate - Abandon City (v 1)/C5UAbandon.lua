-- Independent city panel. UI callbacks only originate orders. On network
-- games each peer restores the city name before revalidating the order.
local C,MAX=Controls,GameDefines.MAX_MAJOR_CIVS
local function yes(v) return v==true or v==1 end
local function tell(i,text)
    if Game.GetActivePlayer()==i then Events.GameplayAlertMessage(text) end
end
local function log(text) print("[C5AC1] "..text) end
local store
local function db() store=store or Modding.OpenSaveData();return store end
local function read(k) return tostring(db().GetValue(k) or "") end
local function write(k,s)
    db().SetValue(k,s)
    assert(read(k)==s,"Save write failed")
end
local function guard(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then log("Order error "..tostring(err)) end
    end
end
-- Abandon City | only voluntary dismantling, separate from conquered cities.
local tag,title="C5AC1","Abandon City"
local function foreignConflict(i)
    local team=Players[i]:GetTeam()
    local t=assert(Teams[team],"Team unavailable")
    for j=0,(GameDefines.MAX_CIV_PLAYERS or GameDefines.MAX_PLAYERS)-1 do
        local other=Players[j]
        if other and other:IsAlive() and not other:IsBarbarian() and other:GetTeam()~=team and yes(t:IsAtWar(other:GetTeam())) then return true end
    end
    return false
end
local function protected(p,c)
    if yes(c:IsOriginalCapital()) or yes(c:IsCapital()) then return "You must keep your capital." end
    for city in p:Cities() do
        if city:GetID()~=c:GetID() and not yes(city:IsRazing()) then return end
    end
    return "Keep at least one other city."
end
local function own(i,c) return c:GetOwner()==i and c:GetOriginalOwner()==i end
local function why(i,p,c)
    if yes(Game.IsOption("GAMEOPTION_NO_CITY_RAZING")) then return "City razing is disabled." end
    if foreignConflict(i) then return "Make peace with all civilisations and city-states first." end
    if yes(c:IsResistance()) or yes(c:IsPuppet()) then return "City unavailable." end
    return protected(p,c)
end
-- A cancelled start must never become valid again if an old network
-- order arrives late. One counter per city, also used after a reload.
local function serialKey(i,c)
    return table.concat({"C5UAC1",i,c:GetX(),c:GetY(),c:GetGameTurnFounded()},"_")
end
local function serial(i,c)
    local v=read(serialKey(i,c))
    if v=="" then return 0 end
    assert(v:match("^%d+$"),"Invalid abandonment serial")
    return tonumber(v)
end
local function quote(i,p,c)
    if not own(i,c) then return nil,nil,nil end
    local burning=yes(c:IsRazing())
    if not burning then
        local reason=why(i,p,c)
        if reason then return nil,reason,title end
    end
    local n=c:GetPopulation()
    return {code=burning and 2 or 1,stamp=n,serial=serial(i,c),label=burning and "Stop Abandoning" or title,
        heading=burning and "Keep this city?" or "Abandon this city?",
        sub=c:GetName().."   [ICON_CITIZEN] "..n,
        body=burning and "Stop dismantling the city. Lost citizens will not return." or
          "The city loses one citizen each turn.[NEWLINE]At zero population it is permanently removed.[NEWLINE][NEWLINE][COLOR_WARNING_TEXT]You receive no gold or population elsewhere.[ENDCOLOR]",
        footer=burning and "The remaining citizens stay here." or "You can stop before the final turn.[NEWLINE]War cancels abandonment automatically.",
        button=burning and "Keep City" or "Confirm Abandonment"},nil,burning and "Stop Abandoning" or title
end
-- Use the native countdown and Stop Razing action, without overriding
-- PlayerCanRaze or modifying the Domination objectives.
local function stop(c)
    local turns=c:GetRazingTurns()
    if turns>0 then c:ChangeRazingTurns(-turns) end
    assert(not yes(c:IsRazing()),"Could not stop abandonment")
end
local function apply(i,p,c,q)
    if q.code==2 then
        stop(c)
        tell(i,"Abandonment stopped in "..c:GetName()..".")
    else
        assert(c:GetRazingTurns()==0 and not why(i,p,c),"City circumstances changed")
        write(serialKey(i,c),tostring(q.serial+1))
        c:ChangeRazingTurns(c:GetPopulation())
        assert(yes(c:IsRazing()),"City rejected the order")
        tell(i,"Abandonment started in "..c:GetName()..".")
    end
end
local function safeguard(i,war)
    if not i or i<0 or i>=MAX then return end
    local p=Players[i]
    if not p or not p:IsAlive() then return end
    for c in p:Cities() do
        if own(i,c) and yes(c:IsRazing()) and (war or why(i,p,c)) then
            stop(c)
            log("Stop "..Game.GetGameTurn().." "..i.." "..c:GetID())
            tell(i,"Abandonment cancelled in "..c:GetName()..".")
        end
    end
end
GameEvents.PlayerDoTurn.Add(guard(function(i) safeguard(i,false) end))
GameEvents.DeclareWar.Add(guard(function(i,against)
    local p=Players[i]
    if not p or p:IsBarbarian() then return end
    local other=false
    for j=0,(GameDefines.MAX_CIV_PLAYERS or GameDefines.MAX_PLAYERS)-1 do
        local q=Players[j]
        if q and q:IsAlive() and not q:IsBarbarian() and q:GetTeam()==against then other=true;break end
    end
    if not other then return end
    for j=0,MAX-1 do
        local q=Players[j]
        if q and q:IsAlive() and (q:GetTeam()==p:GetTeam() or q:GetTeam()==against) then safeguard(j,true) end
    end
end))
GameEvents.CityCaptureComplete.Add(guard(function(old,capital,x,y,new)
    safeguard(old,false)
    safeguard(new,false)
end))

local opened,flight,elapsed,busy,other=nil,nil,0,false,nil
local function eligible(i)
    local p=i and i>=0 and i<MAX and Players[i]
    if p and p:IsAlive() and p:IsHuman() and p:IsTurnActive() then return p end
end
local function active()
    if not yes(UI.IsCityScreenUp()) or yes(UI.IsCityScreenViewingMode()) then return end
    local i=Game.GetActivePlayer()
    local p=eligible(i)
    local c=UI.GetHeadSelectedCity()
    if p and c and c:GetOwner()==i then return i,p,c end
end
local function net() return yes(Game.IsNetworkMultiPlayer()) end
local function token(i,c,q)
    local h=199
    for _,x in ipairs({i,c:GetID(),c:GetX(),c:GetY(),c:GetGameTurnFounded(),Game.GetGameTurn(),q.code,q.stamp,q.serial or 0}) do
        h=(h*65599+x+101)%2147483629
    end
    return h+1
end
local function execute(i,c,code,sig)
    local p=eligible(i)
    if not p or c:GetOwner()~=i then return end
    local q,reason=quote(i,p,c)
    if not q or q.code~=code or token(i,c,q)~=sig then
        tell(i,reason or "Order expired. Review the city again.")
        return
    end
    apply(i,p,c,q)
    log("Applied "..Game.GetGameTurn().." "..i.." "..c:GetID().." "..code)
    if Events.SerialEventCityInfoDirty then Events.SerialEventCityInfoDirty() end
    if Events.SerialEventGameDataDirty then Events.SerialEventGameDataDirty() end
end
-- Same transport as Emergency Powers. Bind the checksum to the plot,
-- preserve localisation keys, and reserve a distinct prefix per action.
local function packet(c,code,sig,name)
    local body=tag..code.."T"..sig.."N"..name
    local h=c:GetX()*177+c:GetY()
    for k=1,#body do h=(h*131+body:byte(k))%65521 end
    return body.."Z"..h
end
local function receive(i,c)
    local raw=c:GetNameKey() or ""
    if raw:sub(1,5)~=tag then return end
    local code,sig,name=raw:match("^"..tag.."([12])T(%d+)N(.+)Z%d+$")
    if not name or #sig>10 or #name>64 then return end
    code,sig=tonumber(code),tonumber(sig)
    if packet(c,code,sig,name)~=raw then return end
    if flight and flight.raw==raw then flight=nil;if LuaEvents then LuaEvents.C5UCityDialog(tag,false) end end
    c:SetName(name,false)
    assert(c:GetNameKey()==name,"Could not restore city name")
    execute(i,c,code,sig)
end
local function poll()
    if busy or not net() then return end
    busy=true
    local ok,err=pcall(function()
        for i=0,MAX-1 do
            local p=Players[i]
            if p and p:IsAlive() and p:IsHuman() then
                for c in p:Cities() do receive(i,c) end
            end
        end
    end)
    busy=false
    if not ok then log("Order error "..tostring(err)) end
end
local function announce(on)
    if LuaEvents then LuaEvents.C5UCityDialog(tag,on) end
end
local function close()
    local wasOpen=opened
    opened=nil
    C.Panel:SetHide(true)
    C.Confirm:SetHide(true)
    C.Cancel:SetHide(true)
    if wasOpen and not flight then announce(false) end
end
local function unavailable(c)
    if not net() then return end
    local name=c:GetNameKey() or ""
    if not Network.SendRenameCity then return "Multiplayer command unavailable." end
    if #name==0 or #name>64 or name:match("^C5%u%u1[12]T%d+N") then return "Check the city name or wait for the other order." end
end
local function refresh()
    local i,p,c=active()
    if not i or other or flight then close();C.Action:SetHide(true);return end
    local q,why,label=quote(i,p,c)
    why=why or unavailable(c)
    if opened and (not q or why or opened.i~=i or token(i,c,q)~=opened.sig) then close() end
    C.Action:SetHide(opened~=nil or not label)
    if not label then return end
    C.Action:SetText(label)
    C.Action:SetDisabled(not q or why~=nil)
    C.Action:SetToolTipString(why or q and (q.heading.."[NEWLINE]"..q.body.."[NEWLINE]"..q.footer) or title)
end
local function open()
    local i,p,c=active()
    if not i or opened or other or flight or unavailable(c) then return end
    local q=quote(i,p,c)
    if not q then return end
    opened={i=i,code=q.code,sig=token(i,c,q)}
    announce(true)
    C.Heading:SetText(q.heading)
    C.Sub:SetText(q.sub)
    C.Body:SetText(q.body)
    C.Footer:SetText(q.footer)
    C.Confirm:SetText(q.button)
    C.Action:SetHide(true)
    C.Panel:SetHide(false)
    C.Cancel:SetHide(false)
    C.Confirm:SetHide(false)
end
local function confirm()
    refresh()
    local i,p,c=active()
    local q=opened
    if not q or not i or q.i~=i or other or flight then return end
    if not net() then
        close()
        execute(i,c,q.code,q.sig)
        refresh()
        return
    end
    local raw=packet(c,q.code,q.sig,c:GetNameKey())
    flight={raw=raw,age=0,i=i}
    close()
    local ok,result=pcall(Network.SendRenameCity,c:GetID(),raw)
    if not ok or result==false then
        flight=nil
        tell(i,"Could not send the order.")
    else poll() end
    if not flight then announce(false) end
end
local lastError
local function safe(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then
            close()
            C.Action:SetHide(true)
            if err~=lastError then log("UI error "..tostring(err));lastError=err end
        end
    end
end
if LuaEvents then
    LuaEvents.C5UCityDialog.Add(function(who,on)
        if who~=tag then
            if on then other=who;C.Action:SetHide(true) elseif other==who then other=nil end
        end
    end)
end
C.Action:RegisterCallback(Mouse.eLClick,safe(open))
C.Confirm:RegisterCallback(Mouse.eLClick,safe(confirm))
C.Cancel:RegisterCallback(Mouse.eLClick,safe(function() close();refresh() end))
ContextPtr:SetInputHandler(function(msg,key)
    if opened and msg==KeyEvents.KeyDown and key==Keys.VK_ESCAPE then close();return true end
    return false
end)
local update=safe(refresh)
ContextPtr:SetUpdate(function(dt)
    elapsed=elapsed+dt
    if elapsed<0.25 then return end
    local f=flight
    poll()
    if flight then
        flight.age=flight.age+elapsed
        if flight.age>8 then
            tell(flight.i,"Order unconfirmed. Check the city before trying again.")
            log("No echo")
            flight=nil
        end
    end
    if f and not flight then announce(false) end
    elapsed=0
    update()
end)
Events.SerialEventCityInfoDirty.Add(poll)
Events.SerialEventCityScreenDirty.Add(poll)
Events.SerialEventEnterCityScreen.Add(update)
Events.SerialEventExitCityScreen.Add(function() close();C.Action:SetHide(true) end)
Events.GameplaySetActivePlayer.Add(function() flight=nil;other=nil;close();announce(false);update() end)
log("Loaded")
