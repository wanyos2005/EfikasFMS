// Package migrations embeds SQL files so they are compiled into the binary.
package migrations

import "embed"

// Public holds migrations for the shared public schema (tenant registry).
//
//go:embed public
var Public embed.FS

// Tenant holds migrations run once per tenant schema on provisioning.
//
//go:embed tenant
var Tenant embed.FS
