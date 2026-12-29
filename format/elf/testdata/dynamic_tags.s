# as dynamic_tags.s -o dynamic_tags.o
# ld -shared -s --hash-style=gnu -z now -z origin -z nodelete -z noseparate-code -soname libdyn.so.1 -rpath '$ORIGIN/lib' --enable-new-dtags --audit=audit.so --depaudit=dep.so -f aux.so -F filter.so -o dynamic_tags.so dynamic_tags.o
.globl f
f: ret
