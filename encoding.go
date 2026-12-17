// Dictionary-file decoding driven by hunspell's .aff SET line. The codepoint
// tables are generated from Python's stdlib codecs and round-trip verified.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

func hexTable(s string) [128]rune {
	var t [128]rune
	fields := strings.Fields(s)
	if len(fields) != 128 {
		panic(fmt.Sprintf("hexTable: want 128 entries, got %d", len(fields)))
	}
	for i, f := range fields {
		r, err := strconv.ParseUint(f, 16, 32)
		if err != nil {
			panic(fmt.Sprintf("hexTable: entry %d: %v", i, err))
		}
		t[i] = rune(r)
	}
	return t
}

var tblISO8859_2 = hexTable(
	"0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 008a 008b 008c 008d 008e 008f " +
		"0090 0091 0092 0093 0094 0095 0096 0097 0098 0099 009a 009b 009c 009d 009e 009f " +
		"00a0 0104 02d8 0141 00a4 013d 015a 00a7 00a8 0160 015e 0164 0179 00ad 017d 017b " +
		"00b0 0105 02db 0142 00b4 013e 015b 02c7 00b8 0161 015f 0165 017a 02dd 017e 017c " +
		"0154 00c1 00c2 0102 00c4 0139 0106 00c7 010c 00c9 0118 00cb 011a 00cd 00ce 010e " +
		"0110 0143 0147 00d3 00d4 0150 00d6 00d7 0158 016e 00da 0170 00dc 00dd 0162 00df " +
		"0155 00e1 00e2 0103 00e4 013a 0107 00e7 010d 00e9 0119 00eb 011b 00ed 00ee 010f " +
		"0111 0144 0148 00f3 00f4 0151 00f6 00f7 0159 016f 00fa 0171 00fc 00fd 0163 02d9 ",
)
var tblISO8859_5 = hexTable(
	"0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 008a 008b 008c 008d 008e 008f " +
		"0090 0091 0092 0093 0094 0095 0096 0097 0098 0099 009a 009b 009c 009d 009e 009f " +
		"00a0 0401 0402 0403 0404 0405 0406 0407 0408 0409 040a 040b 040c 00ad 040e 040f " +
		"0410 0411 0412 0413 0414 0415 0416 0417 0418 0419 041a 041b 041c 041d 041e 041f " +
		"0420 0421 0422 0423 0424 0425 0426 0427 0428 0429 042a 042b 042c 042d 042e 042f " +
		"0430 0431 0432 0433 0434 0435 0436 0437 0438 0439 043a 043b 043c 043d 043e 043f " +
		"0440 0441 0442 0443 0444 0445 0446 0447 0448 0449 044a 044b 044c 044d 044e 044f " +
		"2116 0451 0452 0453 0454 0455 0456 0457 0458 0459 045a 045b 045c 00a7 045e 045f ",
)
var tblISO8859_7 = hexTable(
	"0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 008a 008b 008c 008d 008e 008f " +
		"0090 0091 0092 0093 0094 0095 0096 0097 0098 0099 009a 009b 009c 009d 009e 009f " +
		"00a0 2018 2019 00a3 20ac 20af 00a6 00a7 00a8 00a9 037a 00ab 00ac 00ad 00ae 2015 " +
		"00b0 00b1 00b2 00b3 0384 0385 0386 00b7 0388 0389 038a 00bb 038c 00bd 038e 038f " +
		"0390 0391 0392 0393 0394 0395 0396 0397 0398 0399 039a 039b 039c 039d 039e 039f " +
		"03a0 03a1 00d2 03a3 03a4 03a5 03a6 03a7 03a8 03a9 03aa 03ab 03ac 03ad 03ae 03af " +
		"03b0 03b1 03b2 03b3 03b4 03b5 03b6 03b7 03b8 03b9 03ba 03bb 03bc 03bd 03be 03bf " +
		"03c0 03c1 03c2 03c3 03c4 03c5 03c6 03c7 03c8 03c9 03ca 03cb 03cc 03cd 03ce 00ff ",
)
var tblISO8859_15 = hexTable(
	"0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 008a 008b 008c 008d 008e 008f " +
		"0090 0091 0092 0093 0094 0095 0096 0097 0098 0099 009a 009b 009c 009d 009e 009f " +
		"00a0 00a1 00a2 00a3 20ac 00a5 0160 00a7 0161 00a9 00aa 00ab 00ac 00ad 00ae 00af " +
		"00b0 00b1 00b2 00b3 017d 00b5 00b6 00b7 017e 00b9 00ba 00bb 0152 0153 0178 00bf " +
		"00c0 00c1 00c2 00c3 00c4 00c5 00c6 00c7 00c8 00c9 00ca 00cb 00cc 00cd 00ce 00cf " +
		"00d0 00d1 00d2 00d3 00d4 00d5 00d6 00d7 00d8 00d9 00da 00db 00dc 00dd 00de 00df " +
		"00e0 00e1 00e2 00e3 00e4 00e5 00e6 00e7 00e8 00e9 00ea 00eb 00ec 00ed 00ee 00ef " +
		"00f0 00f1 00f2 00f3 00f4 00f5 00f6 00f7 00f8 00f9 00fa 00fb 00fc 00fd 00fe 00ff ",
)
var tblISO8859_16 = hexTable(
	"0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 008a 008b 008c 008d 008e 008f " +
		"0090 0091 0092 0093 0094 0095 0096 0097 0098 0099 009a 009b 009c 009d 009e 009f " +
		"00a0 0104 0105 0141 20ac 201e 0160 00a7 0161 00a9 0218 00ab 0179 00ad 017a 017b " +
		"00b0 00b1 010c 0142 017d 201d 00b6 00b7 017e 010d 0219 00bb 0152 0153 0178 017c " +
		"00c0 00c1 00c2 0102 00c4 0106 00c6 00c7 00c8 00c9 00ca 00cb 00cc 00cd 00ce 00cf " +
		"0110 0143 00d2 00d3 00d4 0150 00d6 015a 0170 00d9 00da 00db 00dc 0118 021a 00df " +
		"00e0 00e1 00e2 0103 00e4 0107 00e6 00e7 00e8 00e9 00ea 00eb 00ec 00ed 00ee 00ef " +
		"0111 0144 00f2 00f3 00f4 0151 00f6 015b 0171 00f9 00fa 00fb 00fc 0119 021b 00ff ",
)
var tblCP1250 = hexTable(
	"20ac 0081 201a 0083 201e 2026 2020 2021 0088 2030 0160 2039 015a 0164 017d 0179 " +
		"0090 2018 2019 201c 201d 2022 2013 2014 0098 2122 0161 203a 015b 0165 017e 017a " +
		"00a0 02c7 02d8 0141 00a4 0104 00a6 00a7 00a8 00a9 015e 00ab 00ac 00ad 00ae 017b " +
		"00b0 00b1 02db 0142 00b4 00b5 00b6 00b7 00b8 0105 015f 00bb 013d 02dd 013e 017c " +
		"0154 00c1 00c2 0102 00c4 0139 0106 00c7 010c 00c9 0118 00cb 011a 00cd 00ce 010e " +
		"0110 0143 0147 00d3 00d4 0150 00d6 00d7 0158 016e 00da 0170 00dc 00dd 0162 00df " +
		"0155 00e1 00e2 0103 00e4 013a 0107 00e7 010d 00e9 0119 00eb 011b 00ed 00ee 010f " +
		"0111 0144 0148 00f3 00f4 0151 00f6 00f7 0159 016f 00fa 0171 00fc 00fd 0163 02d9 ",
)
var tblCP1251 = hexTable(
	"0402 0403 201a 0453 201e 2026 2020 2021 20ac 2030 0409 2039 040a 040c 040b 040f " +
		"0452 2018 2019 201c 201d 2022 2013 2014 0098 2122 0459 203a 045a 045c 045b 045f " +
		"00a0 040e 045e 0408 00a4 0490 00a6 00a7 0401 00a9 0404 00ab 00ac 00ad 00ae 0407 " +
		"00b0 00b1 0406 0456 0491 00b5 00b6 00b7 0451 2116 0454 00bb 0458 0405 0455 0457 " +
		"0410 0411 0412 0413 0414 0415 0416 0417 0418 0419 041a 041b 041c 041d 041e 041f " +
		"0420 0421 0422 0423 0424 0425 0426 0427 0428 0429 042a 042b 042c 042d 042e 042f " +
		"0430 0431 0432 0433 0434 0435 0436 0437 0438 0439 043a 043b 043c 043d 043e 043f " +
		"0440 0441 0442 0443 0444 0445 0446 0447 0448 0449 044a 044b 044c 044d 044e 044f ",
)
var tblCP1252 = hexTable(
	"20ac 0081 201a 0192 201e 2026 2020 2021 02c6 2030 0160 2039 0152 008d 017d 008f " +
		"0090 2018 2019 201c 201d 2022 2013 2014 02dc 2122 0161 203a 0153 009d 017e 0178 " +
		"00a0 00a1 00a2 00a3 00a4 00a5 00a6 00a7 00a8 00a9 00aa 00ab 00ac 00ad 00ae 00af " +
		"00b0 00b1 00b2 00b3 00b4 00b5 00b6 00b7 00b8 00b9 00ba 00bb 00bc 00bd 00be 00bf " +
		"00c0 00c1 00c2 00c3 00c4 00c5 00c6 00c7 00c8 00c9 00ca 00cb 00cc 00cd 00ce 00cf " +
		"00d0 00d1 00d2 00d3 00d4 00d5 00d6 00d7 00d8 00d9 00da 00db 00dc 00dd 00de 00df " +
		"00e0 00e1 00e2 00e3 00e4 00e5 00e6 00e7 00e8 00e9 00ea 00eb 00ec 00ed 00ee 00ef " +
		"00f0 00f1 00f2 00f3 00f4 00f5 00f6 00f7 00f8 00f9 00fa 00fb 00fc 00fd 00fe 00ff ",
)
var tblCP1253 = hexTable(
	"20ac 0081 201a 0192 201e 2026 2020 2021 0088 2030 008a 2039 008c 008d 008e 008f " +
		"0090 2018 2019 201c 201d 2022 2013 2014 0098 2122 009a 203a 009c 009d 009e 009f " +
		"00a0 0385 0386 00a3 00a4 00a5 00a6 00a7 00a8 00a9 00aa 00ab 00ac 00ad 00ae 2015 " +
		"00b0 00b1 00b2 00b3 0384 00b5 00b6 00b7 0388 0389 038a 00bb 038c 00bd 038e 038f " +
		"0390 0391 0392 0393 0394 0395 0396 0397 0398 0399 039a 039b 039c 039d 039e 039f " +
		"03a0 03a1 00d2 03a3 03a4 03a5 03a6 03a7 03a8 03a9 03aa 03ab 03ac 03ad 03ae 03af " +
		"03b0 03b1 03b2 03b3 03b4 03b5 03b6 03b7 03b8 03b9 03ba 03bb 03bc 03bd 03be 03bf " +
		"03c0 03c1 03c2 03c3 03c4 03c5 03c6 03c7 03c8 03c9 03ca 03cb 03cc 03cd 03ce 00ff ",
)
var tblKOI8R = hexTable(
	"2500 2502 250c 2510 2514 2518 251c 2524 252c 2534 253c 2580 2584 2588 258c 2590 " +
		"2591 2592 2593 2320 25a0 2219 221a 2248 2264 2265 00a0 2321 00b0 00b2 00b7 00f7 " +
		"2550 2551 2552 0451 2553 2554 2555 2556 2557 2558 2559 255a 255b 255c 255d 255e " +
		"255f 2560 2561 0401 2562 2563 2564 2565 2566 2567 2568 2569 256a 256b 256c 00a9 " +
		"044e 0430 0431 0446 0434 0435 0444 0433 0445 0438 0439 043a 043b 043c 043d 043e " +
		"043f 044f 0440 0441 0442 0443 0436 0432 044c 044b 0437 0448 044d 0449 0447 044a " +
		"042e 0410 0411 0426 0414 0415 0424 0413 0425 0418 0419 041a 041b 041c 041d 041e " +
		"041f 042f 0420 0421 0422 0423 0416 0412 042c 042b 0417 0428 042d 0429 0427 042a ",
)
var tblKOI8U = hexTable(
	"2500 2502 250c 2510 2514 2518 251c 2524 252c 2534 253c 2580 2584 2588 258c 2590 " +
		"2591 2592 2593 2320 25a0 2219 221a 2248 2264 2265 00a0 2321 00b0 00b2 00b7 00f7 " +
		"2550 2551 2552 0451 0454 2554 0456 0457 2557 2558 2559 255a 255b 0491 255d 255e " +
		"255f 2560 2561 0401 0404 2563 0406 0407 2566 2567 2568 2569 256a 0490 256c 00a9 " +
		"044e 0430 0431 0446 0434 0435 0444 0433 0445 0438 0439 043a 043b 043c 043d 043e " +
		"043f 044f 0440 0441 0442 0443 0436 0432 044c 044b 0437 0448 044d 0449 0447 044a " +
		"042e 0410 0411 0426 0414 0415 0424 0413 0425 0418 0419 041a 041b 041c 041d 041e " +
		"041f 042f 0420 0421 0422 0423 0416 0412 042c 042b 0417 0428 042d 0429 0427 042a ",
)

func decodeLatin1(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b))
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

func decodeTable(b []byte, t *[128]rune) string {
	var sb strings.Builder
	sb.Grow(len(b))
	for _, c := range b {
		if c < 0x80 {
			sb.WriteByte(c)
		} else {
			sb.WriteRune(t[c-0x80])
		}
	}
	return sb.String()
}

func normalizeSET(s string) string {
	var sb strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch r {
		case '-', '_', ' ', '.':
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

func decoderForSET(set string) (func([]byte) string, bool) {
	tbl := func(t *[128]rune) func([]byte) string {
		return func(b []byte) string { return decodeTable(b, t) }
	}
	switch normalizeSET(set) {
	case "UTF8", "CP65001":
		return func(b []byte) string { return string(b) }, true
	case "ISO88591", "LATIN1", "ISO", "CP819", "ASCII", "USASCII", "ANSIX341968", "L1":
		return decodeLatin1, true
	case "ISO88592":
		return tbl(&tblISO8859_2), true
	case "ISO88595":
		return tbl(&tblISO8859_5), true
	case "ISO88597":
		return tbl(&tblISO8859_7), true
	case "ISO885915", "LATIN9":
		return tbl(&tblISO8859_15), true
	case "ISO885916":
		return tbl(&tblISO8859_16), true
	case "CP1250", "WINDOWS1250", "MS1250":
		return tbl(&tblCP1250), true
	case "CP1251", "WINDOWS1251", "MS1251":
		return tbl(&tblCP1251), true
	case "CP1252", "WINDOWS1252", "MS1252":
		return tbl(&tblCP1252), true
	case "CP1253", "WINDOWS1253", "MS1253":
		return tbl(&tblCP1253), true
	case "KOI8R", "KOI", "CSKOI8", "KOI8":
		return tbl(&tblKOI8R), true
	case "KOI8U":
		return tbl(&tblKOI8U), true
	}
	return nil, false
}

func setLineFromAff(aff []byte) (string, bool) {
	for _, line := range strings.Split(string(aff), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.EqualFold(fields[0], "SET") {
			if len(fields) >= 2 {
				return fields[1], true
			}
			return "ISO8859-1", true
		}
	}
	return "", false
}

func siblingAff(dicPath string) string {
	dir, file := filepath.Split(dicPath)
	return filepath.Join(dir, strings.TrimSuffix(file, filepath.Ext(file))+".aff")
}

func decodeFileBytes(data []byte, affPath string) string {
	if affPath != "" {
		if affData, err := os.ReadFile(affPath); err == nil {
			if set, ok := setLineFromAff(affData); ok {
				if dec, ok := decoderForSET(set); ok {
					return dec(data)
				}
				fmt.Fprintf(os.Stderr, "wordlist-lsp: warning: unknown SET %q in %s, detecting encoding\n", set, affPath)
			}
		}
	}
	if utf8.Valid(data) {
		return string(data)
	}
	return decodeLatin1(data)
}

func readDecoded(path, affPath string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return decodeFileBytes(data, affPath), nil
}
