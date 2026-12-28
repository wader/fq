# as --64 -o section_flags_le.o section_flags.s
# powerpc64-linux-gnu-as -mbig -o section_flags_be.o section_flags.s
	.section .tdata,"awT",@progbits
	.byte 1
	.section .text.group,"axG",@progbits,group,comdat
	.byte 2
	.section .text.retain,"axR",@progbits
	.byte 3
	.section .excluded,"e",@progbits
	.byte 4
	.section .compressed,"0x800",@progbits
	.byte 5
