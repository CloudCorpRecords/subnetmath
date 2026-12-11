# BUILD — subnetmath (Go)

Date: 2026-12-06. Status: built and tested locally, staged, NOT published.

## What it does

IPv4/IPv6 CIDR calculator. `info` describes a block (network, last
address, broadcast, netmask, wildcard for IPv4, prefix length, exact
address count at any size via math/big); `contains` tests an IP
against a block; `overlaps` tests two blocks; `split` enumerates all
subnets of a new prefix length with a 65,536 cap (errors instead of
truncating). Pure local computation, stdlib only (net/netip,
math/big), no network access, zero external module dependencies.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: subnet_info, subnet_contains, subnet_overlaps, subnet_split).

## Toolchain note

Built with the clean official go1.23.4 at ~/workspace/tools/go-clean
(the pre-existing ~/workspace/tools/go tree is a mismatched source
checkout that cannot rebuild the standard library; see the cronnext
BUILD record).

## Test output

```
$ gofmt -l .        (clean after one formatting pass on mcp.go)
$ go vet ./...      (clean)
$ go test ./...
ok  github.com/CloudCorpRecords/subnetmath  0.036s
```

7 test functions, all passing: IPv4 /24 full info (with host-bit
masking), /31 and /32 edges, IPv6 /126 and the 2^96 count for a /32,
contains (in/out/family-mismatch/bad-IP), overlaps, split for IPv4
and IPv6 plus both error bounds, parse errors.

CLI smoke (verified): info 192.168.1.0/24 full table; info
2001:db8::/126 --json; contains → true; overlaps 10.0.0.0/8 vs
172.16.0.0/12 → false; split /24 → four /26 blocks in order.

MCP smoke (verified over stdio): initialize → subnetmath 0.1.0;
subnet_info 10.0.0.0/8 → count 16777216, netmask 255.0.0.0;
subnet_split 2001:db8::/126 → four /128s.

## Files

- go.mod — module github.com/CloudCorpRecords/subnetmath, go 1.23
- subnet.go — prefix parsing, info, contains, overlaps, split
- main.go — CLI (info / contains / overlaps / split / mcp)
- mcp.go — MCP stdio server (JSON-RPC 2.0, stdlib only)
- subnet_test.go — unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/subnetmath)
- .goreleaser.yaml — release layout for publish time
- BUILD.md — this record
