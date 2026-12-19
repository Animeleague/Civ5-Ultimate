/* Test 6E, VMC 92. Only invoked for a valid, living capitulated team after
   the game has enforced its speed-specific minimum.  Voluntary agreements
   retain the game's shorter minimum. No historical comparisons. */
static int qualifies(int citizens, int sponsor, int tax, int fundedSteps) {
    if (citizens <= 0 || sponsor <= 0) return 0;
    if (tax < 0 || tax > 25) tax = 0;
    if ((unsigned)fundedSteps > 5) fundedSteps = 0;
    int need = tax ? 40 - tax : 40 + 5 * fundedSteps;
    return citizens * 100 >= sponsor * need;
}
#ifdef __i386__
#define API __attribute__((thiscall,visibility("hidden")))
#define LOCAL __attribute__((visibility("hidden")))
extern LOCAL unsigned char *teams, *players, globals[];
extern int API leader(void *);
extern int API taxRate(void *,int);
extern API void *classInfo(void *,int);
extern int API classCount(void *,int);
enum { firstLevel = 156, lastLevel = 160 };
/* The diplomatic team leader's current rate controls team independence.
   A zero-yield marker records the level actually paid even when the
   separate Food and Happiness bonuses were capped. */
__attribute__((section(".rule"))) int independence(unsigned char *v, int master) {
    if (!teams || !players || (unsigned)master >= 64) return 0;
    unsigned char *m = teams + master * 0xe10;
    int id = leader(v);
    if ((unsigned)id >= 22) return 0;
    int tax = taxRate(m,id), steps=0;
    unsigned char *p = players + id * 0xf7f4;
    if (tax<=0 && classInfo(globals,lastLevel) && *(int **)(p+0xf4c)) {
        for (int i=lastLevel;i>=firstLevel;--i)
            if (classCount(p,i)>0) {steps=i-firstLevel+1;break;}
    }
    return qualifies(*(int *)(v+0x18),*(int *)(m+0x18),tax,steps);
}
#endif
