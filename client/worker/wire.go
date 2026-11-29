//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	registryservicecontrolv1 "go.microcore.dev/registry-control-contract/gen/microcore/registry/service/control/v1"
	"go.microcore.dev/runtime/log"
	grpcclient "go.microcore.dev/runtime/transport/grpc/client"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

type Options struct {
	ClientManager      grpcclient.Manager
	Token              string
	Name               string
	Version            string
	ServiceDescriptors []protoreflect.FileDescriptor
	RoutingDescriptor  protoreflect.FileDescriptor
	Host               string
	Port               uint32
}

func Init(opts *Options) (Worker, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newFileDescriptorSet,
		newWorker,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("registry/sdk/client/worker")
}

func newFileDescriptorSet(
	opts *Options,
) (*descriptorpb.FileDescriptorSet, error) {
	const (
		unvisited = iota
		visiting
		visited
	)

	states := make(map[string]int)
	files := make(map[string]*descriptorpb.FileDescriptorProto)
	ordered := make([]*descriptorpb.FileDescriptorProto, 0)

	var collect func(protoreflect.FileDescriptor) error

	collect = func(file protoreflect.FileDescriptor) error {
		name := file.Path()

		switch states[name] {
		case visiting:
			return fmt.Errorf("cyclic descriptor dependency %q", name)
		case visited:
			if !proto.Equal(
				files[name],
				protodesc.ToFileDescriptorProto(file),
			) {
				return fmt.Errorf("conflicting descriptor file %q", name)
			}
			return nil
		}

		descriptor := protodesc.ToFileDescriptorProto(file)

		states[name] = visiting
		files[name] = descriptor

		imports := file.Imports()

		for i := 0; i < imports.Len(); i++ {
			dependency := imports.Get(i)

			if err := collect(dependency.FileDescriptor); err != nil {
				return fmt.Errorf(
					"descriptor %q depends on %q: %w",
					name,
					dependency.Path(),
					err,
				)
			}
		}

		states[name] = visited
		ordered = append(ordered, descriptor)

		return nil
	}

	for _, descriptor := range opts.ServiceDescriptors {
		if descriptor == nil {
			continue
		}

		if err := collect(descriptor); err != nil {
			return nil, fmt.Errorf("collect service descriptors: %w", err)
		}
	}

	return &descriptorpb.FileDescriptorSet{
		File: ordered,
	}, nil
}

func newWorker(
	opts *Options,
	config *Config,
	logger *slog.Logger,
	serviceDescriptors *descriptorpb.FileDescriptorSet,
) (Worker, error) {
	i, err := NewWorker(
		&WorkerConfig{
			Config:                 config,
			InstancesServiceClient: registryservicecontrolv1.NewInstancesServiceClient(opts.ClientManager.Core()),
			Logger:                 logger,
			Token:                  opts.Token,
			Name:                   opts.Name,
			Version:                opts.Version,
			ServiceDescriptors:     serviceDescriptors,
			RoutingDescriptor:      protodesc.ToFileDescriptorProto(opts.RoutingDescriptor),
			Host:                   opts.Host,
			Port:                   opts.Port,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new registry client worker: %w", err)
	}

	return i, nil
}
