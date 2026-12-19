set -eu
src=.
gcc -Wall -Werror -O2 "$src/TestIndependence.c" -o check-rule
./check-rule
gcc -m32 -Os -ffreestanding -fpie -fvisibility=hidden -fno-stack-protector -fno-asynchronous-unwind-tables -mpreferred-stack-boundary=2 -Wall -Werror -c "$src/Independence.c" -o rule.o
cat > rule.ld <<'LD'
leader = 0x10230af0;
teams = 0x104688b8;
players = 0x104672e4;
globals = 0x10444708;
taxRate = 0x1022fec0;
classInfo = 0x1010adc0;
classCount = 0x1017c750;
SECTIONS { . = 0x10380540; .text : { *(.rule) *(.text*) *(.got*) } /DISCARD/ : { *(.comment*) *(.note*) } }
LD
ld -melf_i386 -T rule.ld -o rule.elf rule.o
objcopy -O binary -j .text rule.elf rule.bin
