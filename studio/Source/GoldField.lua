-- Inserted into copies of the local setup menus by the player installer.
-- The built-in setter expects booleans. Batch the bits into one settings broadcast.
local function C5URefreshGold() end
do
    local box = Controls.C5UGoldEdit
    local multiplayer = @MULTI@
    local writing = false
    local function key(bit)
        return string.format("GAMEOPTION_C5UG_%02d", bit)
    end
    local function editable()
        if (PreGame.GetLoadFileName() or "") ~= "" then return false end
        return not multiplayer or CanEditGameOptions()
    end
    local function readAmount()
        local code = 0
        for bit = 0,16 do
            local v = PreGame.GetGameOption(key(bit))
            if v == true or v == 1 then code = code + 2^bit end
        end
        if code == 0 then return 500 end
        if code > 100000 then return 0 end
        return code - 1
    end
    local function show(n)
        local value = string.format("%d", n)
        if box:GetText() ~= value then
            writing = true
            box:SetText(value)
            writing = false
        end
    end
    if box then
        C5URefreshGold = function()
            if writing then return end
            box:SetDisabled(not editable())
            show(readAmount())
        end
        box:RegisterCallback(function()
            if writing then return end
            if not editable() then C5URefreshGold(); return end
            local raw = box:GetText() or ""
            if raw ~= "" and (not raw:match("^%d+$") or #raw > 5) then
                show(readAmount())
                return
            end
            -- A temporarily empty field has the default value while editing.
            local amount = tonumber(raw) or 500
            if amount == readAmount() then return end
            local code = amount + 1
            writing = true
            for bit = 0,16 do
                local name = key(bit)
                local v = PreGame.GetGameOption(name)
                local enabled = code % 2 == 1
                if (v == 1 or v == true) ~= enabled then PreGame.SetGameOption(name, enabled) end
                code = math.floor(code/2)
            end
            if multiplayer then SendGameOptionChanged() end
            writing = false
            if readAmount() ~= amount then show(readAmount()) end
        end)
    end
end
