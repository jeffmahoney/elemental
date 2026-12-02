/*
Copyright © 2025-2026 SUSE LLC
SPDX-License-Identifier: Apache-2.0

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package transaction

import (
	"context"
	"fmt"

	"github.com/suse/elemental/v3/pkg/block/lsblk"
	"github.com/suse/elemental/v3/pkg/deployment"
	"github.com/suse/elemental/v3/pkg/sys"
	"github.com/suse/elemental/v3/pkg/unpack"
)

type transactionState int

const FstabFile = "/etc/fstab"

const (
	started transactionState = iota + 1
	committed
	failed
)

func New(ctx context.Context, s *sys.System, d *deployment.Deployment, name string) (Interface, error) {
	switch name {
	case "snapper":
		return NewSnapper(ctx, s), nil
	case "overwrite":
		return NewOverwrite(ctx, s, d, lsblk.NewLsDevice(s)), nil
	}

	return nil, fmt.Errorf("unknown snapshotter '%s'", name)
}

type Merge struct {
	Old      string // old unmodified tree
	New      string // new base tree where modifications should be applied
	Modified string // modified tree on top of the old tree
}

type Transaction struct {
	ID   int
	Path string
	// BasePath is the root of the snapshot the transaction started from, the system that is upgraded. It is
	// empty for a first installation and for transactions that have no such tree.
	BasePath string
	// BaseIsActive is true if the snapshot the transaction started from is the one the system is running, so the
	// shared RW paths carry the labels of its SE Linux policy. After a rollback the default snapshot, the one the
	// transaction starts from, can be another one than the running system.
	BaseIsActive bool
	Merges       map[string]*Merge

	status transactionState
}

// Committed reports whether the transaction reached the point of no return: the new snapshot is in place, even if
// the commit reported an error afterwards (e.g. in its cleanup).
func (t *Transaction) Committed() bool {
	return t.status == committed
}

type Interface interface {
	Init(deployment.Deployment) (UpgradeHelper, error)
	Start() (*Transaction, error)
	Commit(trans *Transaction, cleanup func() error) error
	Rollback(*Transaction, error) error

	GetActiveSnapshotIDs() ([]int, error)
}

type UpgradeHelper interface {
	SyncImageContent(*deployment.ImageSource, *Transaction, ...unpack.Opt) error
	Merge(*Transaction) error
	UpdateFstab(*Transaction) error
	Lock(*Transaction) error
	GenerateKernelCmdline(*Transaction) string
}
