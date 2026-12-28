// genproto compiles the WoWSims .proto files with a pure-Go parser and runs
// protoc-gen-go on them, so no protoc binary is needed.
//
//	go run . -proto <engine>/proto -out <engine>/sim/core -plugin <path to protoc-gen-go>
package main

import (
	"bytes"
	"context"
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func main() {
	protoDir := flag.String("proto", "", "folder holding the .proto files")
	outDir := flag.String("out", "", "folder the go_package paths are written under")
	plugin := flag.String("plugin", "protoc-gen-go", "protoc-gen-go binary")
	flag.Parse()

	matches, err := filepath.Glob(filepath.Join(*protoDir, "*.proto"))
	if err != nil || len(matches) == 0 {
		log.Fatalf("no .proto files in %q: %v", *protoDir, err)
	}
	var names []string
	for _, m := range matches {
		names = append(names, filepath.Base(m))
	}
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{ImportPaths: []string{*protoDir}}),
	}
	files, err := compiler.Compile(context.Background(), names...)
	if err != nil {
		log.Fatal(err)
	}

	// Every file and its imports, each once, dependencies first.
	var all []*descriptorpb.FileDescriptorProto
	seen := map[string]bool{}
	var add func(fd protoreflect.FileDescriptor)
	add = func(fd protoreflect.FileDescriptor) {
		if seen[fd.Path()] {
			return
		}
		seen[fd.Path()] = true
		imports := fd.Imports()
		for i := 0; i < imports.Len(); i++ {
			add(imports.Get(i).FileDescriptor)
		}
		all = append(all, protodesc.ToFileDescriptorProto(fd))
	}
	for _, f := range files {
		add(f)
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: names,
		ProtoFile:      all,
		Parameter:      proto.String("Mgoogle/protobuf/descriptor.proto=google.golang.org/protobuf/types/descriptorpb"),
	}
	in, err := proto.Marshal(req)
	if err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command(*plugin)
	cmd.Stdin = bytes.NewReader(in)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("%s: %v", *plugin, err)
	}
	res := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out, res); err != nil {
		log.Fatal(err)
	}
	if res.Error != nil {
		log.Fatal(res.GetError())
	}
	for _, f := range res.File {
		path := filepath.Join(*outDir, filepath.FromSlash(f.GetName()))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(f.GetContent()), 0o644); err != nil {
			log.Fatal(err)
		}
		log.Printf("wrote %s", path)
	}
}
