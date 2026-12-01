def fq_tmpl_adoc($opts):
	# use to expand:
	# ```jq-eval
	# ...
	# ```
	# pass along $opts to use format_sections for man/html format
	# list differences
	gsub(
		"////jq-eval\n(?<expr>[\\s\\S]*?)\n////jq-eval";
		[eval(.expr; {variables: {opts: $opts}})] | join("\n")
	) |
	# image::display_decode_value_d.svg[]
	if $opts.replace_svg then
		gsub(
			"image::(?<image>.*?)\\[\\]";
			( .image
			| gsub(".svg"; ".txt")
			| open
			| tostring
			| "[source,console]\n----\n\(.)----\n"
			)
		)
	end |
	gsub(
		"\\$FQ_VERSION";
		_main_input.version
	);
