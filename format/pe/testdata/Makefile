# debian: apt install gcc-mingw-w64-x86-64 gcc-mingw-w64-i686 clang lld llvm mono-mcs openssl osslsigncode

export SOURCE_DATE_EPOCH = 1700000000

MINGW64 = x86_64-w64-mingw32
MINGW32 = i686-w64-mingw32
CFLAGS = -Os -fno-ident -fno-asynchronous-unwind-tables
LDFLAGS = -nostdlib -Wl,--no-insert-timestamp

TARGETS = \
	mingw_amd64.obj mingw_amd64.dll mingw_amd64.exe mingw_i386.dll mingw_i386.exe \
	lld_amd64.obj lld_amd64.exe lld_arm64.exe dotnet.exe signed.exe

all: $(TARGETS)

clean:
	rm -f $(TARGETS)

mingw_amd64.obj: hello.c
	$(MINGW64)-gcc $(CFLAGS) -c -o $@ hello.c

mingw_amd64.dll: hello.c hello.def
	$(MINGW64)-gcc $(CFLAGS) $(LDFLAGS) -s -shared -DDLL -Wl,-e,DllMain -o $@ hello.c hello.def

# not stripped, has symbols and long section names
mingw_amd64.exe: hello.c hello.rc hello.manifest mingw_amd64.dll
	$(MINGW64)-windres hello.rc hello.res.o
	$(MINGW64)-gcc $(CFLAGS) -g1 $(LDFLAGS) -Wl,-e,entry -o $@ hello.c hello.res.o mingw_amd64.dll -lkernel32 -luser32
	rm hello.res.o

mingw_i386.dll: hello.c hello.def
	$(MINGW32)-gcc $(CFLAGS) $(LDFLAGS) -s -shared -DDLL -Wl,-e,_DllMain@12 -o $@ hello.c hello.def

mingw_i386.exe: hello.c mingw_i386.dll
	$(MINGW32)-gcc $(CFLAGS) $(LDFLAGS) -s -Wl,-e,_entry -o $@ hello.c mingw_i386.dll -lkernel32 -luser32

# codeview, load config, tls, delay import and import by ordinal
lld_amd64.obj: lld.c
	clang --target=x86_64-pc-windows-msvc -Os -c -o $@ lld.c

lld_%.exe: lld.c lld.def
	clang --target=$(subst arm64,aarch64,$(subst amd64,x86_64,$*))-pc-windows-msvc -Os -c -o lld_$*.tmp.obj lld.c
	llvm-dlltool -m $(subst amd64,i386:x86-64,$*) -d lld.def -l lld_$*.tmp.lib
	llvm-dlltool -m $(subst amd64,i386:x86-64,$*) -d lld_delay.def -l lld_$*.delay.lib
	lld-link /nologo /nodefaultlib /entry:entry /subsystem:console /debug /pdbaltpath:lld.pdb /Brepro \
		/delayload:delay.dll /out:$@ lld_$*.tmp.obj lld_$*.tmp.lib lld_$*.delay.lib
	rm -f lld_$*.tmp.obj lld_$*.tmp.lib lld_$*.delay.lib lld_$*.pdb

dotnet.exe: hello.cs
	mcs -out:$@ hello.cs

signed.exe: mingw_i386.exe
	openssl req -x509 -newkey rsa:2048 -nodes -keyout key.tmp.pem -out cert.tmp.pem -days 36500 -subj "/CN=fq test"
	osslsigncode sign -certs cert.tmp.pem -key key.tmp.pem -in $< -out $@
	rm key.tmp.pem cert.tmp.pem
