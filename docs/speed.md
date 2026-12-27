# Speed and memory

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26, gofast v0.16.0), reading the text of the RTF files of its second set took 0.47 s with one worker and 0.12 s with 24; striprtf took 9.69 and 1.12 s, Kreuzberg 12.18 and 9.77 s, pandoc 59.57 and 8.94 s. Go's garbage collector can be given more memory for less work with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the library and its command keep Go's default, 100. The 1,000 RTF files of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-25/REPORT.md) (251 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.16.1, in gofast v0.15.0, on 2026-12-25):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 1.04 s | 186 MB | 0.23 s | 246 MB |
| 200 | 0.97 s | 188 MB | 0.22 s | 368 MB |
| 400 | 0.93 s | 312 MB | 0.20 s | 529 MB |
