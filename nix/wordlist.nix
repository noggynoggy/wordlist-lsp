# Builds the ranked wordlist TSV the completion server reads.
#
# Sources, in rank order: word-frequency lists (OpenSubtitles-based),
# SCOWL frequency bands, generated English inflections (en_US-large),
# German base words (de_DE.dic). `languages` selects which language
# sources are included; the merge script still gets every argument
# (skipped sources are left out, not error out).
{ pkgs, languages ? [ "en" "de" ] }:
let
  en-us-dict = "${pkgs.hunspellDicts.en_US-large}/share/hunspell";
  de-dic = "${pkgs.hunspellDicts.de_DE}/share/hunspell/de_DE.dic";
  scowl-dir = "${pkgs.scowl}/share/scowl";

  # English inflected forms generated from the .aff/.dic at build time
  inflections = pkgs.runCommand "wordaid-inflections" { } ''
    ${pkgs.python3}/bin/python3 ${../gen-inflections.py} \
      ${en-us-dict}/en_US.aff ${en-us-dict}/en_US.dic > $out
  '';

  # Real word frequencies (OpenSubtitles-based), pinned; fetched once at
  # build time, everything downstream is offline. English first, then
  # German — the merge script ranks SCOWL/inflection leftovers behind these.
  en-freq = pkgs.fetchurl {
    url = "https://raw.githubusercontent.com/hermitdave/FrequencyWords/master/content/2018/en/en_50k.txt";
    sha256 = "0n5lrx97g5fsm60w97qsa2d3x3m4k2blvpciaxayy9hibd0gylak";
  };
  de-freq = pkgs.fetchurl {
    url = "https://raw.githubusercontent.com/hermitdave/FrequencyWords/master/content/2018/de/de_50k.txt";
    sha256 = "0nvhd1h8b5qdz04yq5ir58mhjc8k3p2k6araakk6z2vyzm30brfr";
  };

  # frequencies + SCOWL bands + inflections + German base words -> ranked TSV
in pkgs.runCommand "wordaid-wordlist" { } ''
  ${pkgs.python3}/bin/python3 ${../merge-wordlist.py} \
    ${scowl-dir} ${inflections} ${de-dic} ${en-freq} ${de-freq} \
    --languages=${pkgs.lib.concatStringsSep "," languages} > $out
''
