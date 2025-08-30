// A generated module for DockerImages functions
//
// This module has been generated via dagger init and serves as a reference to
// basic module structure as you get started with Dagger.
//
// Two functions have been pre-created. You can modify, delete, or add to them,
// as needed. They demonstrate usage of arguments and return types using simple
// echo and grep commands. The functions can be called from the dagger CLI or
// from one of the SDKs.
//
// The first line in this comment block is a short description line and the
// rest is a long description with more detail on the module's purpose or usage,
// if appropriate. All modules should have a short description.

package main

import (
	"context"
	"dagger/docker-images/internal/dagger"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"deedles.dev/xiter"
)

type DockerImages struct{}

var melange = dag.Melange().WithKeygen()

func (m *DockerImages) GeeseFS(platform dagger.Platform) *dagger.Directory {
	version := "0.43.2"
	versionWithV := fmt.Sprintf("v%s", version)

	source := dag.Git("https://github.com/yandex-cloud/geesefs.git").Tag(versionWithV).Tree(dagger.GitRefTreeOpts{
		DiscardGitDir: true,
	})

	build := dag.Go(dagger.GoOpts{
		Source:  source,
		Version: "1.25.0",
		Ldflags: []string{"-X", fmt.Sprintf("main.Version=%s", version)},
	}).Build(dagger.GoBuildOpts{
		Platform:  platform,
		NoSymbols: true,
		NoDwarf:   true,
	})

	melangeConfig := makeConfigFile(map[string]any{
		"package": map[string]any{
			"name":        "geesefs",
			"version":     version,
			"description": "Finally, a good FUSE FS implementation over S3",

			"copyright": []any{
				map[string]any{
					"license": "Apache-2.0",
				},
			},
			"dependencies": map[string]any{
				"runtime": []string{
					"ca-certificates-bundle",
				},
			},
		},

		"environment": map[string]any{
			"contents": map[string]any{
				"keyring": []any{
					"https://packages.wolfi.dev/os/wolfi-signing.rsa.pub",
				},
				"repositories": []any{
					"https://packages.wolfi.dev/os",
				},
				"packages": []string{
					"wolfi-base",
				},
			},
		},

		"pipeline": []any{
			map[string]any{
				"name": "Copy executable",
				"runs": strings.Join([]string{
					"BIN_DIR='${{ targets.destdir }}/usr/bin'",
					`mkdir -p "$BIN_DIR"`,
					`cp bin/geesefs "$BIN_DIR/geesefs"`,
				}, "\n"),
			},
		},
	})

	return melange.
		Build(melangeConfig, dagger.MelangeBuildOpts{
			SourceDir: build,
			Arch:      []dagger.Platform{platform},
		})
}

func (m *DockerImages) S3Driver(platform dagger.Platform) *dagger.Directory {
	// Version to be found at: https://github.com/yandex-cloud/k8s-csi-s3/blob/50fb6362c406d877f09bc2fe4b14f7e73b24219d/pkg/driver/driver.go#L36
	version := "1.34.7"

	// tags follow geesefs for whatever reason.
	source := dag.Git("https://github.com/yandex-cloud/k8s-csi-s3.git").Tag("v0.43.2").Tree(dagger.GitRefTreeOpts{
		DiscardGitDir: true,
	})

	build := dag.Go(dagger.GoOpts{
		Source:  source,
		Version: "1.25.0",
	}).Build(dagger.GoBuildOpts{
		NoSymbols: true,
		NoDwarf:   true,
		Platform:  platform,
	})

	melangeConfig := makeConfigFile(map[string]any{
		"package": map[string]any{
			"name":        "csi-s3-driver",
			"version":     version,
			"description": "GeeseFS-based CSI for mounting S3 buckets as PersistentVolumes",

			"copyright": []any{
				map[string]any{
					"license": "Apache-2.0",
				},
			},
			"dependencies": map[string]any{
				"runtime": []string{
					"ca-certificates-bundle",
					"s3fs-fuse",
					"geesefs",
				},
			},
		},

		"environment": map[string]any{
			"contents": map[string]any{
				"keyring": []any{
					"https://packages.wolfi.dev/os/wolfi-signing.rsa.pub",
				},
				"repositories": []any{
					"https://packages.wolfi.dev/os",
				},
				"packages": []string{
					"wolfi-base",
				},
			},
		},

		"pipeline": []any{
			map[string]any{
				"name": "Copy executable",
				"runs": strings.Join([]string{
					"BIN_DIR='${{ targets.destdir }}/usr/bin'",
					`mkdir -p "$BIN_DIR"`,
					`cp bin/s3driver "$BIN_DIR/csi-s3-driver"`,
				}, "\n"),
			},
		},
	})

	return melange.
		Build(melangeConfig, dagger.MelangeBuildOpts{
			SourceDir: build,
			Arch:      []dagger.Platform{platform},
		})
}

func (m *DockerImages) s3CSI() *dagger.ApkoBuild {
	apkoConfig := makeConfigFile(map[string]any{
		"contents": map[string]any{
			"keyring": []any{
				"https://packages.wolfi.dev/os/wolfi-signing.rsa.pub",
			},
			"repositories": []any{
				"https://packages.wolfi.dev/os",
			},
			"packages": []any{
				"ca-certificates-bundle",
				"wolfi-base",
				"csi-s3-driver",
			},
		},
		"entrypoint": map[string]any{
			"command": "/usr/bin/csi-s3-driver",
		},
	})

	platforms := []dagger.Platform{"linux/amd64", "linux/arm64"}

	repos := make([]*dagger.Directory, 0)

	for _, platform := range platforms {
		repos = append(repos, m.GeeseFS(platform), m.S3Driver(platform))
	}

	keys := xiter.Map(slices.Values(repos), func(repo *dagger.Directory) *dagger.File {
		return repo.File("melange.rsa.pub")
	})

	return dag.Apko().Build(apkoConfig, dagger.ApkoBuildOpts{
		RepositoryAppend: repos,
		KeyringAppend:    slices.Collect(keys),
		Arch:             platforms,
		Tag:              "k8s-csi-s3",
	})
}

func (m *DockerImages) CI(ctx context.Context, repository string, username string, password *dagger.Secret) (string, error) {
	image := m.s3CSI()
	tag := fmt.Sprintf("%s/k8s-csi-s3:1.34.7-0.43.2", repository)

	return image.
		WithRegistryAuth(username, password, dagger.ApkoBuildWithRegistryAuthOpts{
			Address: repository,
		}).
		Publish([]string{tag}).
		Address(ctx)
}

func makeConfigFile(contents map[string]any) *dagger.File {
	s, err := json.Marshal(contents)
	if err != nil {
		panic(fmt.Sprintf("error while serializing value to json: %v", err))
	}

	return dag.File("config.yaml", string(s))
}
