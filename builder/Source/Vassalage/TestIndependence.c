#include "Independence.c"
#include <stdio.h>
int main(void) {
 int n=0;
 for(int m=1;m<=1200;m++)
 for(int r=-25;r<=25;r+=5){
  int first=(m*(40-r)+99)/100;
  for(int p=first-1;p<=first+1;p++){
    if(qualifies(p,m,r>0?r:0,r<0?-r/5:0)!=(p>=first))return 1;
    n++;
  }
 }
 if(qualifies(0,30,25,0)||qualifies(12,0,0,5)||!qualifies(12,30,0,0)||
    qualifies(12,30,0,1)||!qualifies(13,20,0,5)||!qualifies(3,20,25,5))return 2;
 printf("PASS %d population boundary cases and zero, stale and exact thresholds\n",n);
}
