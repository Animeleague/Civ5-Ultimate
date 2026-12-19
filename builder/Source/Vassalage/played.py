# Specific Test 6E game model. Execute only the local VMC92 eligibility,
# cooling-off and team getter functions with a synthetic match.
from pathlib import Path
import struct,hashlib
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EAX,UC_X86_REG_ECX,UC_X86_REG_EIP,UC_X86_REG_ESP
b=Path('CvGameCore_Expansion2.dll').read_bytes()
assert hashlib.sha256(b).hexdigest()=='5f7e8b427c5577f8dfdcc47877bcec7f9aea4767243bb3161fff9dfbeea0ef7d'
u=Uc(UC_ARCH_X86,UC_MODE_32)
u.mem_map(0x10000000,0x800000)
u.mem_map(0x100000,0x700000)
u.mem_write(0x10001000,b[0x400:0x37fc00])
def w(a,v):u.mem_write(a,struct.pack('<I',v&0xffffffff))
def speed(uc,addr,size,_):
 sp=uc.reg_read(UC_X86_REG_ESP)
 uc.reg_write(UC_X86_REG_EAX,0x120000)
 uc.reg_write(UC_X86_REG_ESP,sp+4)
 uc.reg_write(UC_X86_REG_EIP,int.from_bytes(uc.mem_read(sp,4),'little'))
u.hook_add(UC_HOOK_CODE,speed,begin=0x100f11a0,end=0x100f11a0)
v=0x200000+5*0xe10;m=0x200000+4*0xe10;p=0x300000+8*0xf7f4
for a,z in [(0x104688b8,0x200000),(0x104672e4,0x300000),(v+4,5),(v+0xbac,4),(v+12,1),(m+12,1),(m+4,4),(p+0x97c,1),(p+0x2c,8),(0x1042d630,0x130000),(0x130004,0x140000),(0x140020,5),(p+0xf4c,0x180000),(0x10444708+0x910,0x190000),(0x10444708+0x914,0x190000+161*4),(0x190000+160*4,1)]:w(a,z)
def run(entry,master=4):
 w(0x1f0000,0x107ffff0);w(0x1f0004,master)
 u.reg_write(UC_X86_REG_ESP,0x1f0000);u.reg_write(UC_X86_REG_ECX,v)
 u.emu_start(entry,0x107ffff0,count=1200)
 assert u.reg_read(UC_X86_REG_EIP)==0x107ffff0 and u.reg_read(UC_X86_REG_ESP)==0x1f0008
 return u.reg_read(UC_X86_REG_EAX)&255
n=0
for cap,vol in [(33,10),(50,10),(75,15),(150,30)]:
 w(0x120188,vol);w(0x12018c,cap);w(0x120190,cap)
 for elapsed in [-1,0,cap-1,cap,cap+1]:
  w(v+0xbc0+4*4,elapsed)
  assert run(0x1022fee0)==int(0<=elapsed<cap)
 for voluntary in [0,1]:
  w(v+0xbb0,voluntary)
  term=vol if voluntary else cap
  for turns in [term-1,term,term+1]:
   w(v+0xbb4,turns)
   for rate in range(-25,26,5):
    w(m+0xd58+8*4,max(rate,0))
    for paid in [0,1]:
     for k in range(1,6):w(0x180000+(155+k)*4,int(paid and -rate==k*5))
     for sp in [3,30,100,137]:
      w(m+24,sp)
      threshold=(sp*(40-(rate if paid or rate>0 else 0))+99)//100
      for vp in [max(1,threshold-1),threshold,threshold+1]:
       w(v+24,vp)
       for old in [1,1000]:
        w(v+0x14,old);w(v+0xbb8,1001-old);w(v+0xbbc,old)
        got=run(0x1022fce0)
        assert got==int(turns>=term and (voluntary or vp>=threshold)),(cap,voluntary,turns,rate,paid,sp,vp,old,got)
        n+=1
print("PASS",n,"actual 32-bit VMC eligibility runs and 20 same-sponsor cooldown checks in Unicorn, synthetic teams and speed data")
