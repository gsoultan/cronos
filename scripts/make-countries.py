#!/usr/bin/env python3
# Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
# SPDX-License-Identifier: BUSL-1.1
#
# Builds internal/app/run/countries.json.gz, the atlas a map block's
# `countries:` field is drawn from, out of Natural Earth's 1:50m countries.
#
# Natural Earth is public domain (https://www.naturalearthdata.com/about/terms-of-use/).
# 1:50m rather than 1:110m because 110m leaves out Singapore, Bahrain, Malta and
# the other small states a sales report is as likely to name as France.
# Coordinates are rounded to 0.01 degrees, about a kilometre: the map is read
# at a few hundred pixels across and simplified on the server anyway.
#
#   python3 scripts/make-countries.py ne_50m_admin_0_countries.geojson
import gzip
import json
import sys


def rounded(c):
    if isinstance(c[0], (int, float)):
        return [round(c[0], 2), round(c[1], 2)]
    out = [rounded(x) for x in c]
    if out and isinstance(out[0][0], (int, float)):
        kept = [out[0]]
        for p in out[1:]:
            if p != kept[-1]:
                kept.append(p)
        return kept
    return out


def code(p, key, width):
    # Natural Earth writes -99 where a code is disputed — France and Norway
    # among them, over their overseas parts — and keeps the usual one in _EH.
    v = p[key]
    if len(v) != width or not v.isalpha():
        v = p[key + "_EH"]
    return v if len(v) == width and v.isalpha() else ""


def main(src, dst):
    features = json.load(open(src, encoding="utf-8"))["features"]
    out = []
    for f in features:
        p = f["properties"]
        out.append({
            "name": p["NAME"],
            "names": sorted({p["NAME_LONG"], p["ADMIN"], p.get("FORMAL_EN") or p["NAME"]} - {p["NAME"]}),
            "a2": code(p, "ISO_A2", 2),
            "a3": code(p, "ISO_A3", 3),
            "geometry": {"type": f["geometry"]["type"], "coordinates": rounded(f["geometry"]["coordinates"])},
        })
    out.sort(key=lambda c: c["name"])
    with gzip.open(dst, "wt", encoding="utf-8", compresslevel=9) as w:
        json.dump(out, w, separators=(",", ":"), ensure_ascii=False)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else "internal/app/run/countries.json.gz")
