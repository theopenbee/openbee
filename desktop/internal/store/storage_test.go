package store_test

import (
	"net/http"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/store/storetest"
)

func withStorage(st *fakeapi.State) {
	st.StorageFiles = []fakeapi.StorageFile{
		{Key: "execution_logs", Bytes: 600, AgeDays: 200},
		{Key: "execution_logs", Bytes: 100, AgeDays: 2},
		{Key: "chat_uploads", Bytes: 50, AgeDays: 120},
		{Key: "workers", Bytes: 300, AgeDays: 400},
		{Key: "other", Bytes: 7, AgeDays: 400},
	}
}

func loadedStorage(t *testing.T) (*store.Store, *fakeapi.Server, *storetest.Fixture) {
	t.Helper()
	st, fake, fix := signedIn(t, withStorage)
	st.StorageUsage.Ensure()
	st.StorageCleanup.Ensure()
	fix.Settle(t)
	return st, fake, fix
}

func TestStorageResourcesLoad(t *testing.T) {
	st, _, _ := loadedStorage(t)
	if got := st.StorageCleanup.Data; got != (api.StorageCleanup{RetentionDays: 90}) {
		t.Fatalf("cleanup = %+v, want disabled with 90 days", got)
	}
	usage := st.StorageUsage.Data
	if usage.TotalBytes != 1057 || usage.Items[0].Key != "execution_logs" || !usage.Items[0].Cleanable {
		t.Fatalf("usage = %+v", usage)
	}
}

func TestSaveStorageCleanupStoresSavedSettings(t *testing.T) {
	st, fake, fix := loadedStorage(t)
	want := api.StorageCleanup{Enabled: true, RetentionDays: 30}
	if err := call(t, fix, func(done func(error)) { st.SaveStorageCleanup(want, done) }); err != nil {
		t.Fatalf("SaveStorageCleanup: %v", err)
	}
	if st.StorageCleanup.Data != want {
		t.Fatalf("cleanup after save = %+v, want %+v", st.StorageCleanup.Data, want)
	}
	if fake.Snapshot().StorageCleanup != want {
		t.Fatal("the server did not record the settings")
	}
}

func TestSaveStorageCleanupKeepsSettingsOnError(t *testing.T) {
	st, _, fix := loadedStorage(t)
	err := call(t, fix, func(done func(error)) { st.SaveStorageCleanup(api.StorageCleanup{Enabled: true}, done) })
	if !api.IsStatus(err, http.StatusBadRequest) {
		t.Fatalf("err = %v, want a 400", err)
	}
	if st.StorageCleanup.Data.Enabled {
		t.Fatal("a rejected save changed the cached settings")
	}
}

func TestRunStorageCleanupReportsResultAndRefreshesUsage(t *testing.T) {
	st, fake, fix := loadedStorage(t)
	var got api.StorageCleanupResult
	err := call(t, fix, func(done func(error)) {
		st.RunStorageCleanup(90, func(res api.StorageCleanupResult, err error) {
			got = res
			done(err)
		})
	})
	if err != nil {
		t.Fatalf("RunStorageCleanup: %v", err)
	}
	if got != (api.StorageCleanupResult{Files: 2, Bytes: 650}) {
		t.Fatalf("result = %+v", got)
	}
	fix.Settle(t)
	if st.StorageUsage.Data.TotalBytes != 407 {
		t.Fatalf("usage total after cleanup = %d, want 407", st.StorageUsage.Data.TotalBytes)
	}
	if n := len(fake.Calls(http.MethodGet, "/api/storage/usage")); n != 2 {
		t.Fatalf("usage reads = %d, want 2", n)
	}
}
