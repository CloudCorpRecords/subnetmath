# subnetmath

An IPv4/IPv6 CIDR calculator: describe a block, test membership, test
overlap, and split blocks into subnets. Pure local computation, Go
standard library only (net/netip, math/big), no network access.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## CLI

```
subnetmath info 192.168.1.0/24
# cidr:           192.168.1.0/24
# version:        IPv4
# network:        192.168.1.0
# last:           192.168.1.255
# broadcast:      192.168.1.255
# netmask:        255.255.255.0
# wildcard:       0.0.0.255
# prefix length:  24
# address count:  256

subnetmath contains 192.168.0.0/16 192.168.1.1   # true
subnetmath overlaps 10.0.0.0/8 10.1.0.0/16       # true
subnetmath split 192.168.1.0/24 26
# 192.168.1.0/26, 192.168.1.64/26, 192.168.1.128/26, 192.168.1.192/26
```

`info` accepts `--json`. Address counts are exact at any size (a /32
IPv6 block reports 2^96 in full). `split` caps output at 65,536
subnets and errors instead of truncating.

## MCP

`subnetmath mcp` serves four tools over stdio: `subnet_info`,
`subnet_contains`, `subnet_overlaps`, `subnet_split`.

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
