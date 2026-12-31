// Package gorgs provides a small, dependency-free command-line flag parser
// for Go programs.
//
// Flags are registered on a Parser with Register, parsed from an argument
// slice with Parse, and read through typed getters such as GetString, GetInt,
// and GetBool. Flags support long and short names, default values, required
// validation, and generated --help output.
//
// Basic usage:
//
//	p := gorgs.NewParser()
//	if err := p.Register(gorgs.Flag{
//		Name:      "name",
//		ShortName: "n",
//		Type:      gorgs.StringFlag,
//		Required:  true,
//	}); err != nil {
//		log.Fatal(err)
//	}
//
//	if err := p.Parse(os.Args[1:]); err != nil {
//		log.Fatal(err)
//	}
//
//	name, err := p.GetString("name")
package gorgs
