// Copyright (C) 2024 Red Hat
// SPDX-License-Identifier: Apache-2.0

package controllers

import (
	"github.com/softwarefactory-project/sf-operator/controllers/libs/base"
	apiv1 "k8s.io/api/core/v1"
)

func MkZuulCapacityContainer(
	openshiftUser bool,
	corporateCMExists bool,
	awsConfigExists bool,
) apiv1.Container {
	container := base.MkContainer("zuul-capacity", base.ZuulCapacityImage(), openshiftUser)
	container.Args = []string{"--port", "9100"}
	container.Env = []apiv1.EnvVar{
		base.MkEnvVar("OS_CLIENT_CONFIG_FILE", "/.openstack/clouds.yaml"),
	}
	container.Ports = []apiv1.ContainerPort{
		base.MkContainerPort(9100, "zuul-capacity"),
	}
	container.ReadinessProbe = base.MkReadinessHTTPProbe("/", 9100)
	container.VolumeMounts = []apiv1.VolumeMount{
		{
			Name:      "nodepool-config",
			MountPath: "/etc/nodepool",
			ReadOnly:  true,
		},
		{
			Name:      "zookeeper-client-tls",
			MountPath: "/tls/client",
			ReadOnly:  true,
		},
		{
			Name:      "nodepool-providers-secrets",
			SubPath:   "clouds.yaml",
			MountPath: "/.openstack/clouds.yaml",
			ReadOnly:  true,
		},
	}

	// Mount existing nodepool-ca volume for CA certs
	if corporateCMExists {
		container.VolumeMounts = append(
			container.VolumeMounts,
			apiv1.VolumeMount{
				Name:      "nodepool-ca",
				MountPath: TrustedCAExtractedMountPath,
			})
	}

	// Mount the aws.config profile (e.g. a "prekv" profile) so zuul-capacity can
	// also report nodepool aws driver providers. Not all deployments configure
	// one, and subPath-mounting a missing Secret key fails the pod, hence the check.
	if awsConfigExists {
		container.VolumeMounts = append(
			container.VolumeMounts,
			apiv1.VolumeMount{
				Name:      "nodepool-providers-secrets",
				SubPath:   "aws.config",
				MountPath: "/.aws/config",
				ReadOnly:  true,
			})
		container.Env = append(container.Env, base.MkEnvVar("AWS_CONFIG_FILE", "/.aws/config"))
	}

	return container
}
