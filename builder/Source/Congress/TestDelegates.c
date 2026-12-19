/* Standalone Linux x86 test of the allocation function. No Civ V required.
   gcc -m32 -Os -nostdlib -static -fno-pie -fno-stack-protector -o check TestDelegates.c
   ./check   (0 means success)
*/
#include "Delegates.c"
static unsigned char mock[64*0xe10];
unsigned char *teams __attribute__((section(".table")))=mock;
static int teamOf[22], masters[64], leaders[64], count[22], active[22], refreshes[22];
static int session;
#define API(n) __attribute__((section(n),noinline))
int API(".pt") playerTeam(int i){return teamOf[i];}
int METHOD API(".mt") masterTeam(Team *p){return masters[((unsigned char*)p-teams)/0xe10];}
int METHOD API(".ld") leader(Team *p){return leaders[((unsigned char*)p-teams)/0xe10];}
unsigned char METHOD API(".vm") votingMember(League *l,int v){return l==&session && (unsigned)v<22 && active[v];}
int METHOD API(".ov") ordinaryVotes(League *l,int v,int refresh){
 if (!votingMember(l,v)) return 0;
 if(refresh)refreshes[v]++;
 return count[v];
}
#define check(c) do{if(!(c))return __LINE__;}while(0)
static int get(int i){return delegates(&session,i,0);}
static int run(void){
 for(int i=0;i<64;i++)masters[i]=leaders[i]=-1;
 for(int i=0;i<22;i++){teamOf[i]=21-i;leaders[21-i]=i;active[i]=1;count[i]=i+2;}
 check(get(0)==2 && get(1)==3 && get(21)==23 && get(-1)==0 && get(22)==0);
 masters[20]=21;
 check(get(0)==5 && get(1)==0 && get(2)==4);
 count[1]+=6;check(get(0)==11 && get(1)==0);
 masters[19]=21;check(get(0)==15 && get(2)==0);
 teamOf[3]=21;check(get(3)==5 && get(0)==15);
 teamOf[4]=20;check(get(0)==21 && get(4)==0);
 active[0]=0;check(get(1)==9 && get(2)==4 && get(4)==6);
 active[0]=1;masters[20]=-1;check(get(0)==6 && get(1)==9 && get(4)==6);
 masters[19]=-1;check(get(0)==2);
 for(int i=0;i<22;i++){teamOf[i]=21-i;leaders[21-i]=i;refreshes[i]=0;}
 unsigned seed=12345;
 for(int n=0;n<10000;n++){
   int total=0,output=0,want[22]={0};
   for(int i=0;i<22;i++){
    seed=1664525u*seed+1013904223u;
    count[i]=(seed>>16)%82;
    active[i]=((seed>>7)&7)!=0;
    masters[21-i]=i<5||((seed>>6)&1)?-1:21-(int)(seed%5);
    refreshes[i]=0;
   }
   for(int i=0;i<22;i++)if(active[i]){
    int m=masters[21-i];int payee=m>=0 && active[21-m]?21-m:i;
    total+=count[i];want[payee]+=count[i];
   }
   for(int j=21;j>=0;j--){
    int v=delegates(&session,j,1);
    check(v==want[j] && get(j)==v);output+=v;
   }
   for(int i=0;i<22;i++)check(refreshes[i]==active[i]);
   check(total==output);
 }
 return 0;
}
#ifdef __i386__
void _start(void){int result=run();__asm__ volatile("int $0x80"::"a"(1),"b"(result));__builtin_unreachable();}
#else
int main(void){return run();}
#endif
