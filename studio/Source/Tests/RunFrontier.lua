-- Pass the extracted C5UFrontier.lua path as the first argument. Run from this folder with Lua 5.1.
local f=assert(io.open(arg[1],"rb"))
local src=f:read("*a")
f:close()
print(assert(loadfile("FrontierEvents.lua"))(src))
