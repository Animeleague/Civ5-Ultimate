local path=arg[1].."/TradeLogic.lua"
assert(loadfile(path))
local f=assert(io.open(path))
local src=f:read("*a"):gsub("\r","")
f:close()
local sold=0
local a=assert(src:match("(function OnChoosePocketVote.-)\nfunction RefreshPocketVotes"))
local function team(v) return {IsVassalOfSomeone=function() return v end} end
Teams={[3]=team(true),[4]=team(false)}
Players={[1]={GetTeam=function()return 3 end},[2]={GetTeam=function()return 4 end}}
Game={GetNumActiveLeagues=function() return 1 end, GetActiveLeague=function()return {GetCoreVotesForMember=function()return 3 end}end}
g_LeagueVoteList={{ID=12,VoteChoice=1,Repeal=false}}
g_Deal={AddVoteCommitment=function()sold=sold+1 end}
DisplayDeal=function()end
DoUIDealChangedByHuman=function()end
assert(load(a))()
OnChoosePocketVote(1,1);assert(sold==0)
OnChoosePocketVote(2,1);assert(sold==1)
print("PASS vassal vote trade blocked and independent vote trade retained in trade screen simulation")
