/* Test 6D, VMC 92. Allocate each major member's normal delegation once.
   Called at session allocation and for the two visible starting totals.
   This never changes saved votes in a sitting or vote costs/thresholds. */
#ifdef __i386__
#define METHOD __attribute__((thiscall))
#else
#define METHOD
#endif
#define LOCAL __attribute__((visibility("hidden")))
typedef void League;
typedef void Team;
enum { MaxMajors=22, MaxTeams=64 };
extern LOCAL int METHOD ordinaryVotes(League *,int,int);
extern LOCAL unsigned char METHOD votingMember(League *,int);
extern LOCAL int playerTeam(int);
extern LOCAL int METHOD masterTeam(Team *);
extern LOCAL int METHOD leader(Team *);
extern LOCAL unsigned char *teams;
static Team *team(int id) { return teams + id * 0xe10; }
static int recipient(League *league,int source) {
    int t=playerTeam(source);
    if ((unsigned)t>=MaxTeams) return source;
    int master=masterTeam(team(t));
    if ((unsigned)master>=MaxTeams || t==master) return source;
    /* No duplication on a shared team. Keep the original allocation
       if a master has ceased to be a valid voting member. */
    int owner=leader(team(master));
    if ((unsigned)owner>=MaxMajors || playerTeam(owner)!=master ||
        !votingMember(league,owner) || masterTeam(team(master))!=-1) return source;
    return owner;
}
int METHOD __attribute__((section(".congress"))) delegates(League *league,int player,int refresh) {
    int total=ordinaryVotes(league,player,refresh);
    if ((unsigned)player>=MaxMajors || !teams || !votingMember(league,player)) return total;
    if (recipient(league,player)!=player) return 0;
    for (int v=0; v<MaxMajors; ++v) {
        if (v!=player && votingMember(league,v) && recipient(league,v)==player) {
            total+=ordinaryVotes(league,v,0);
        }
    }
    return total;
}
