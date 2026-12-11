// subnetmath: IPv4/IPv6 CIDR calculator.
//
// Usage:
//
//	subnetmath info <cidr> [--json]
//	subnetmath contains <cidr> <ip>
//	subnetmath overlaps <cidr> <cidr>
//	subnetmath split <cidr> <new-prefix-length>
//	subnetmath mcp                  serve the same operations over MCP stdio
//
// All computation is local and deterministic.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "subnetmath:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	switch args[0] {
	case "info":
		return cmdInfo(args[1:])
	case "contains":
		return cmdContains(args[1:])
	case "overlaps":
		return cmdOverlaps(args[1:])
	case "split":
		return cmdSplit(args[1:])
	case "mcp":
		return serveMCP()
	case "-h", "--help", "help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `subnetmath - IPv4/IPv6 CIDR calculator

Commands:
  info <cidr> [--json]
      Network, last/broadcast address, netmask, wildcard, address count.
  contains <cidr> <ip>
      Print true or false.
  overlaps <cidr> <cidr>
      Print true or false.
  split <cidr> <new-prefix-length>
      List all subnets of the given size (cap 65536).
  mcp
      Serve subnet_info, subnet_contains, subnet_overlaps, subnet_split
      over MCP stdio.
`)
}

func cmdInfo(args []string) error {
	asJSON := false
	var cidr string
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		} else if cidr == "" {
			cidr = a
		}
	}
	if cidr == "" {
		return fmt.Errorf("info needs a CIDR argument")
	}
	p, err := ParsePrefix(cidr)
	if err != nil {
		return err
	}
	info := InfoOf(p)
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}
	fmt.Printf("cidr:           %s\n", info.CIDR)
	fmt.Printf("version:        IPv%d\n", info.Version)
	fmt.Printf("network:        %s\n", info.Network)
	fmt.Printf("last:           %s\n", info.Last)
	if info.Broadcast != "" {
		fmt.Printf("broadcast:      %s\n", info.Broadcast)
		fmt.Printf("netmask:        %s\n", info.Netmask)
		fmt.Printf("wildcard:       %s\n", info.Wildcard)
	}
	fmt.Printf("prefix length:  %d\n", info.PrefixLen)
	fmt.Printf("address count:  %s\n", info.Count)
	return nil
}

func cmdContains(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("contains needs <cidr> <ip>")
	}
	p, err := ParsePrefix(args[0])
	if err != nil {
		return err
	}
	ok, err := Contains(p, args[1])
	if err != nil {
		return err
	}
	fmt.Println(ok)
	return nil
}

func cmdOverlaps(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("overlaps needs <cidr> <cidr>")
	}
	a, err := ParsePrefix(args[0])
	if err != nil {
		return err
	}
	b, err := ParsePrefix(args[1])
	if err != nil {
		return err
	}
	ok, err := Overlaps(a, b)
	if err != nil {
		return err
	}
	fmt.Println(ok)
	return nil
}

func cmdSplit(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("split needs <cidr> <new-prefix-length>")
	}
	p, err := ParsePrefix(args[0])
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(strings.TrimPrefix(args[1], "/"))
	if err != nil {
		return fmt.Errorf("bad prefix length %q", args[1])
	}
	subs, err := Split(p, n)
	if err != nil {
		return err
	}
	for _, s := range subs {
		fmt.Println(s.String())
	}
	return nil
}
