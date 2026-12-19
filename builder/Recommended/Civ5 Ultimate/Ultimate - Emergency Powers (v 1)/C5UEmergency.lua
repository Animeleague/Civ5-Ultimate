-- Civ V Ultimate / Emergency Powers T7 / VMC 92
-- Both city actions share a quote, confirmation and synchronised order.
-- The current city owns the action. All peers validate the same quote.
local DRAFT,FUND=1,2
local LIMIT,TURNS=5,5
local PRICES={GAMESPEED_QUICK=175,GAMESPEED_STANDARD=250,GAMESPEED_EPIC=350,GAMESPEED_MARATHON=500}
local function startingCost()
    local id=Game.GetGameSpeedType and Game.GetGameSpeedType()
    if id==nil and PreGame and PreGame.GetGameSpeed then id=PreGame.GetGameSpeed() end
    local speed=id and GameInfo.GameSpeeds[id]
    assert(speed,"Cannot read game speed")
    return PRICES[speed.Type] or 250
end
local function costFor(method,used)
    if method==DRAFT then return used+1 end
    return startingCost()*2^used
end
local C=Controls
local function log(s) print("[C5UEP1] "..s) end
local function yes(v) return v==true or v==1 end
local function notify(i,s)
    if i==Game.GetActivePlayer() then Events.GameplayAlertMessage("Emergency Powers - "..s) end
end
local function player(i)
    if not i or i<0 or i>=GameDefines.MAX_MAJOR_CIVS then return end
    local p=Players[i]
    if p and p:IsAlive() and p:IsHuman() and p:IsTurnActive() and not p:IsMinorCiv() and not p:IsBarbarian() then return p end
end
local store
local function db()
    store=store or Modding.OpenSaveData()
    return store
end
-- Only game events write the global cutoff. The UI and received orders
-- also check current eras for late-era starts and the instant of transition.
local MODERN=GameInfo.Eras["ERA_MODERN"].ID
local END_KEY="C5UEP1_ModernTurn"
local ended=false
local function major(p)
    return p and p:IsAlive() and not p:IsBarbarian() and not p:IsMinorCiv()
end
local function closedAlready()
    if ended then return true end
    local t=db().GetValue(END_KEY)
    if t==nil or t=="" then return false end
    assert(tonumber(t) and tonumber(t)>=0,"Invalid Modern cutoff")
    ended=true
    return true
end
local function reachedModern()
    if closedAlready() then return true end
    for j=0,GameDefines.MAX_MAJOR_CIVS-1 do
        local p=Players[j]
        if major(p) and p:GetCurrentEra()>=MODERN then return true end
    end
    return false
end
-- Prices follow the civilisation even after its capital or another city changes hands.
-- A separate city stamp keeps the one-use limit through a change of owner.
local function history(i)
    local key="C5UEP2_Empire_"..i
    local raw=db().GetValue(key)
    if raw==nil or raw=="" then raw="0:0" end
    local d,f=tostring(raw):match("^(%d+):(%d+)$")
    d,f=tonumber(d),tonumber(f)
    assert(d and f and d<=31 and f<=25,"Invalid empire history")
    return key,raw,d,f
end
local function stamp(n,c)
    local key="C5UEP2_City_"..n.."_"..c:GetGameTurnFounded()
    local raw=db().GetValue(key)
    if raw==nil or raw=="" then raw="unused" end
    if raw=="unused" then return key,raw,-1 end
    local t=tonumber(tostring(raw):match("^T(%d+)$"))
    assert(t and t<=Game.GetGameTurn(),"Invalid city turn")
    return key,raw,t
end
local function price(method,cost)
    if method==FUND then return cost.." gold" end
    return cost..(cost==1 and " citizen" or " citizens")
end
local function target(c)
    local k=c:GetProductionUnit()
    if k and k>=0 then return 1,k end
    k=c:GetProductionBuilding()
    if not k or k<0 then return end
    return 2,k
end
local function quote(i,p,c,n,method)
    if reachedModern() then return nil,"Emergency Powers have ended." end
    if not c or c:GetOwner()~=i or c:IsRazing() or c:IsResistance() or c:IsPuppet() then
        return nil,"City unavailable"
    end
    local turn=Game.GetGameTurn()
    local key,old,drafts,funds=history(i)
    local used=method==DRAFT and drafts or funds
    if used>=LIMIT then return nil,"All uses spent" end
    local kind,item=target(c)
    if not kind then return nil,"Choose a build" end
    local cityKey,cityOld,last=stamp(n,c)
    if last==turn then return nil,"Used this turn" end
    local pop=c:GetPopulation()
    local cost=costFor(method,used)
    if method==DRAFT and pop<=cost then return nil,"Needs "..(cost+1).." population" end
    if method==FUND and p:GetGold()<cost then return nil,"Needs "..cost.." gold" end
    local nextCost=used+1<LIMIT and costFor(method,used+1) or nil
    local updated=table.concat({drafts+(method==DRAFT and 1 or 0),funds+(method==FUND and 1 or 0)},":")
    -- Use the same yield as CityView, including food for settlers, excluding overflow.
    local rate=c:GetCurrentProductionDifferenceTimes100(false,false)
    local before,need=c:GetProductionTimes100(),c:GetProductionNeeded()
    local left=math.floor((need*100-before)/100)
    if left<1 then return nil,"Ready to finish" end
    local turns=TURNS
    local full=math.floor(rate*turns/100)
    local gain=math.min(left,full)
    if gain<1 then return nil,"Output too low" end
    local h=7127
    for _,v in ipairs({i,c:GetID(),c:GetGameTurnFounded(),n,turn,kind,item,method,pop,rate,before,need,gain,cost,turns}) do
        h=(h*65599+v+101)%2147483629
    end
    return {token=h+1,turn=turn,method=method,key=key,old=old,
        cityKey=cityKey,cityOld=cityOld,updated=updated,turns=turns,full=full,nextCost=nextCost,gain=gain,cost=cost,pop=pop,before=before,kind=kind,item=item}
end
local function apply(i,p,c,n,q)
    local s=db()
    local draft=q.method==DRAFT
    local gold=p:GetGold()
    local after=q.before+100*q.gain
    local function write(key,value)
        s.SetValue(key,value)
        assert(s.GetValue(key)==value,"Emergency Powers save write failed")
    end
    local function restore(key,old)
        local v=s.GetValue(key)
        if v~=old and v~=nil and v~="" then write(key,old) end
    end
    -- Reserve both records before changing production. A failed second write
    -- must release the first, including when a save API raises after writing.
    local ok,err=pcall(function()
        write(q.cityKey,"T"..q.turn)
        write(q.key,q.updated)
        c:ChangeProduction(q.gain)
        assert(c:GetProductionTimes100()==after,"Production rejected")
        if draft then
            c:ChangePopulation(-q.cost,true)
            assert(c:GetPopulation()==q.pop-q.cost,"Population rejected")
        else
            p:ChangeGold(-q.cost)
            assert(p:GetGold()==gold-q.cost,"Payment rejected")
        end
    end)
    if not ok then
        -- Undo only changes made by this order. Keep the turn spent if recovery fails.
        local k,t=target(c)
        assert(k==q.kind and t==q.item,"Queue changed during recovery")
        if draft and c:GetPopulation()==q.pop-q.cost then c:ChangePopulation(q.cost,true) end
        if not draft and p:GetGold()==gold-q.cost then p:ChangeGold(q.cost) end
        if c:GetProductionTimes100()==after then c:ChangeProduction(-q.gain) end
        assert(c:GetPopulation()==q.pop and p:GetGold()==gold and c:GetProductionTimes100()==q.before,"Recovery incomplete")
        restore(q.key,q.old)
        restore(q.cityKey,q.cityOld)
        error(err)
    end
    local balance=draft and c:GetPopulation() or p:GetGold()
    log(table.concat({draft and "Conscript" or "Fund",q.turn,i,n,q.gain,after,balance}," "))
    local paid=price(q.method,q.cost)
    notify(i,c:GetName().." gained "..q.gain.." [ICON_PRODUCTION] for "..paid..".")
end
local flight,handling=nil,false
local function network() return yes(Game.IsNetworkMultiPlayer()) end
local function index(c) return Map.GetPlot(c:GetX(),c:GetY()):GetPlotIndex() end
local function execute(i,c,method,token)
    local p=player(i)
    if not p or c:GetOwner()~=i then return end
    local n=index(c)
    local q,why=quote(i,p,c,n,method)
    if not q or q.token~=token then
        notify(i,why or "The order changed. Review the city again.")
        return
    end
    local ok,err=pcall(apply,i,p,c,n,q)
    if not ok then
        log("Order error "..tostring(err))
        notify(i,"Order failed. Check your city and Lua.log before retrying.")
    end
end

-- Network trial. Use the city message for this city only. Include the raw
-- localisation key or custom name, so receivers never need the sender's cache.
-- Checksum identifies normal vs tagged names. It does not authenticate users.
local function packet(n,method,token,name)
    local body="C5EP1"..method.."T"..token.."N"..name
    local h=n+137
    for j=1,#body do h=(h*131+body:byte(j))%65521 end
    return body.."Z"..h
end
local function receive(i,c)
    local raw=c:GetNameKey() or ""
    if raw:sub(1,5)~="C5EP1" then return end
    local method,token,name=raw:match("^C5EP1([12])T(%d+)N(.+)Z%d+$")
    if not name or #token>10 then return end
    method,token=tonumber(method),tonumber(token)
    local n=index(c)
    if packet(n,method,token,name)~=raw then return end
    log("Received order")
    if flight and flight.raw==raw then flight=nil;if LuaEvents then LuaEvents.C5UCityDialog("C5EP1",false) end end
    -- Restore even a stale request before looking at its price or queue.
    c:SetName(name,false)
    if c:GetNameKey()~=name then
        log("Could not restore city name "..n)
        notify(i,"Check the city name. No payment taken.")
        return
    end
    execute(i,c,method,token)
end
local function poll()
    if handling or not network() then return end
    handling=true
    local ok,err=pcall(function()
        for i=0,GameDefines.MAX_MAJOR_CIVS-1 do
            local p=Players[i]
            if p and p:IsAlive() and p:IsHuman() then
                for c in p:Cities() do receive(i,c) end
            end
        end
    end)
    handling=false
    if not ok then log("Order error "..tostring(err)) end
end
local town,viewer,chosen,elapsed=nil,nil,nil,0
-- Sibling buttons use the same input path as the original city launcher.
local otherDialog
if LuaEvents then
    LuaEvents.C5UCityDialog.Add(function(who,on)
        if who~="C5EP1" then
            if on then otherDialog=who;C.Boost:SetHide(true) elseif otherDialog==who then otherDialog=nil end
        end
    end)
end
local function panel(hidden)
    if LuaEvents then LuaEvents.C5UCityDialog("C5EP1",not hidden or flight~=nil) end
    C.Panel:SetHide(hidden)
    C.Draft:SetHide(hidden)
    C.Fund:SetHide(hidden)
    C.Close:SetHide(hidden)
    if hidden then C.Confirm:SetHide(true) end
end
local function close()
    town,chosen=nil,nil
    panel(true)
end
local function endPowers(announce)
    if closedAlready() then return end
    local s=db()
    local t=Game.GetGameTurn()
    s.SetValue(END_KEY,t)
    ended=true
    if tonumber((s.GetValue(END_KEY)))~=t then log("Save write failed for Modern cutoff") end
    close()
    C.Boost:SetHide(true)
    log("Modern cutoff turn "..t)
    if announce then Events.GameplayAlertMessage("The Modern Era has begun. Emergency Powers have ended for all civilisations.") end
end
local function eraChanged(team,era)
    if not era or era<MODERN or closedAlready() then return end
    for j=0,GameDefines.MAX_MAJOR_CIVS-1 do
        local p=Players[j]
        if major(p) and p:GetTeam()==team then endPowers(true);return end
    end
end
-- Also covers starts in later eras and a load after an era change.
local function turnCheck()
    if not closedAlready() and reachedModern() then endPowers(false) end
end
local function active()
    if not yes(UI.IsCityScreenUp()) or yes(UI.IsCityScreenViewingMode()) then return end
    local i=Game.GetActivePlayer()
    local p=player(i)
    local c=UI.GetHeadSelectedCity()
    if p and c and c:GetOwner()==i and not reachedModern() then return i,p,c end
end
local function unavailable(c)
    if flight then return "Waiting for the previous order." end
    if not network() then return end
    if not Network.SendRenameCity then return "Network command unavailable." end
    local name=c:GetNameKey() or ""
    if #name==0 or #name>64 or name:match("^C5EP1[12]T%d+N") then return "Check the city name before continuing." end
end
local function show(q,why,used)
    local line=q and (price(q.method,q.cost).."   + "..q.gain.." [ICON_PRODUCTION]") or why
    return line.."[NEWLINE]"..math.max(0,LIMIT-used).."/"..LIMIT.." remaining"
end
local function refresh()
    local i,p,c=active()
    if viewer~=i then close();viewer=i end
    C.Boost:SetHide(not i or town~=nil or otherDialog~=nil)
    if not i then close();return end
    local why=unavailable(c)
    C.Boost:SetDisabled(why~=nil)
    C.Boost:SetToolTipString(why or "Once per city per turn. Each power has five uses across your empire. Each use adds up to five turns of production.")
    if not town then return end
    if town~=index(c) or why then close();return end
    C.Town:SetText(c:GetName())
    local k=target(c)
    local line="Choose a unit, building or wonder in this city."
    if k then
        line=Locale.ConvertTextKey(c:GetProductionNameKey()).."   "..(c:GetProductionTimes100()/100).." / "..c:GetProductionNeeded().." [ICON_PRODUCTION]"
    end
    C.Queue:SetText(line)
    C.Stock:SetText("Population "..c:GetPopulation().."      Treasury "..p:GetGold().." [ICON_GOLD]"..
        (k and ("      "..(c:GetCurrentProductionDifferenceTimes100(false,false)/100).." [ICON_PRODUCTION] per turn") or ""))
    local d,dwhy=quote(i,p,c,town,DRAFT)
    local f,fwhy=quote(i,p,c,town,FUND)
    C.Draft:SetDisabled(not d)
    C.Fund:SetDisabled(not f)
    local _,_,drafts,funds=history(i)
    C.Fund:SetToolTipString("Starts at "..startingCost().." gold. The price doubles across your empire after each use.")
    C.DraftInfo:SetText(show(d,dwhy,drafts))
    C.FundInfo:SetText(show(f,fwhy,funds))
    local hint="Add up to 5 turns of production. Unused production is lost.[NEWLINE]Each power has 5 uses across your empire."
    if drafts>=LIMIT and funds>=LIMIT then
        hint="Your empire has used all ten Emergency Powers."
    elseif not d and not f then
        hint="No emergency measure is available here this turn."
    end
    if chosen then
        local q
        if chosen.method==DRAFT then q=d else q=f end
        if not q or q.token~=chosen.token then
            log("UI selection invalidated")
            chosen=nil
            hint="Cost or production changed. Choose again."
        else
            local payment=q.method==DRAFT and ("Population falls to "..(q.pop-q.cost)) or ("Treasury falls to "..(p:GetGold()-q.cost).." gold")
            local cap=q.gain<q.full and ("Only "..q.gain.." of "..q.full.." fits. ") or ""
            local nextLine=q.nextCost and ("Next use costs "..price(q.method,q.nextCost).." empire-wide.")
                or ("Final use of "..(q.method==DRAFT and "Emergency Conscription" or "State Funding")..".")
            hint=cap..payment..".[NEWLINE][COLOR_WARNING_TEXT]"..nextLine.."[ENDCOLOR]"
        end
    end
    C.Hint:SetText(hint)
    C.Confirm:SetHide(not chosen)
    C.Confirm:SetDisabled(not chosen or flight~=nil)
    C.Confirm:SetText(not chosen and "Confirm" or ("Spend "..price(chosen.method,chosen.cost)))
    return d,f
end
local function open()
    local i,p,c=active()
    if not i or otherDialog or unavailable(c) then return end
    viewer,town,chosen=i,index(c),nil
    log("UI opened T7")
    panel(false)
    refresh()
end
local function choose(method)
    if not town or flight then return end
    log("UI choice "..method)
    local d,f=refresh()
    if method==DRAFT then chosen=d else chosen=f end
    if not chosen then return end
    refresh()
    if chosen then log("UI payment ready "..method) end
end
local function confirm()
    refresh()
    local i,p,c=active()
    local q=chosen
    if not i or not town or not q or viewer~=i or index(c)~=town or unavailable(c) then return end
    log("UI confirmed "..q.method)
    close()
    if not network() then
        execute(i,c,q.method,q.token)
        return
    end
    local raw=packet(index(c),q.method,q.token,c:GetNameKey())
    flight={i=i,raw=raw,age=0}
    if LuaEvents then LuaEvents.C5UCityDialog("C5EP1",true) end
    log("Sending order")
    local ok,result=pcall(Network.SendRenameCity,c:GetID(),raw)
    if not ok or result==false then
        flight=nil
        if LuaEvents then LuaEvents.C5UCityDialog("C5EP1",false) end
        log("Order error "..tostring(result))
        notify(i,"Could not send this order.")
        return
    end
    poll()
end
local lastError
local function safe(f)
    local ok,err=pcall(f)
    if not ok then
        close()
        if err~=lastError then
            lastError=err
            log("UI error "..tostring(err))
            Events.GameplayAlertMessage("Emergency Powers - interface unavailable. Check Lua.log.")
        end
    end
end
local function bind(c,fn) c:RegisterCallback(Mouse.eLClick,function() safe(fn) end) end
bind(C.Boost,open)
bind(C.Draft,function() choose(DRAFT) end)
bind(C.Fund,function() choose(FUND) end)
bind(C.Confirm,confirm)
bind(C.Close,function() log("UI cancelled");close() end)
C.Close:SetToolTipString("Cancel without spending gold or population.")
C.Draft:SetToolTipString("Costs 1, 2, 3, 4 and then 5 citizens across your empire. At least one citizen must remain.")

ContextPtr:SetInputHandler(function(msg,key)
    if town and msg==KeyEvents.KeyDown and key==Keys.VK_ESCAPE then close();return true end
    return false
end)
ContextPtr:SetUpdate(function(dt)
    if flight then
        flight.age=flight.age+dt
        if flight.age>=8 then
            log("No echo")
            notify(flight.i,"No confirmation. Check your city before retrying.")
            flight=nil
        if LuaEvents then LuaEvents.C5UCityDialog("C5EP1",false) end
        end
    end
    elapsed=elapsed+dt
    if elapsed>=0.2 and not handling then elapsed=0; poll(); safe(refresh) end
end)
-- Keep consuming and restoring any pending city messages after cutoff.
-- execute() rechecks eligibility so an expired request can never pay.
GameEvents.TeamSetEra.Add(eraChanged)
GameEvents.PlayerDoTurn.Add(turnCheck)
Events.SerialEventCityInfoDirty.Add(poll)
Events.SerialEventCityScreenDirty.Add(poll)
Events.SerialEventEnterCityScreen.Add(function() safe(refresh) end)
Events.SerialEventExitCityScreen.Add(function() close(); C.Boost:SetHide(true) end)
Events.GameplaySetActivePlayer.Add(function() close();flight=nil;safe(refresh) end)
log("Loaded Test 7")
