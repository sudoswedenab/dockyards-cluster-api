// Copyright 2025 Sudo Sweden AB
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controllers_test

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/go-logr/logr"
	controlplanev1 "github.com/siderolabs/cluster-api-control-plane-provider-talos/api/v1alpha3"
	dockyardsv1 "github.com/sudoswedenab/dockyards-backend/api/v1alpha3"
	"github.com/sudoswedenab/dockyards-cluster-api/test/mockcrds"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/envtest/komega"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/manager/signals"
)

var (
	ctx context.Context
	mgr manager.Manager
)

func TestMain(m *testing.M) {
	ctx = signals.SetupSignalHandler()

	textHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})
	slogr := logr.FromSlogHandler(textHandler)
	log.SetLogger(slogr)

	binaryAssetsDirectory, err := envtest.SetupEnvtestDefaultBinaryAssetsDirectory()
	if err != nil {
		slogr.Error(err, "error setting up default binary assets directory")
		os.Exit(1)
	}

	environment := envtest.Environment{
		CRDs:                        mockcrds.CRDs,
		DownloadBinaryAssets:        true,
		DownloadBinaryAssetsVersion: "1.37.0",
		BinaryAssetsDirectory:       binaryAssetsDirectory,
	}

	cfg, err := environment.Start()
	if err != nil {
		slogr.Error(err, "error starting environment")
		os.Exit(1)
	}

	scheme := runtime.NewScheme()

	_ = clusterv1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)
	_ = dockyardsv1.AddToScheme(scheme)
	_ = controlplanev1.AddToScheme(scheme)

	mgr, err = manager.New(cfg, manager.Options{
		Scheme: scheme,
	})
	if err != nil {
		slogr.Error(err, "error creating new manager")
		os.Exit(1)
	}

	c := mgr.GetClient()
	komega.SetClient(c)

	go func() {
		err := mgr.Start(ctx)
		if err != nil {
			slogr.Error(err, "error starting manager")
			os.Exit(1)
		}
	}()

	code := m.Run()

	err = environment.Stop()
	if err != nil {
		slogr.Error(err, "ignoring error when stopping environment")
	}

	os.Exit(code)
}
