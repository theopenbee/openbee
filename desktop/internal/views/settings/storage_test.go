package settings_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/views/settings"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	storageUsagePath   = "/api/storage/usage"
	storageCleanupPath = "/api/storage/cleanup"
	storageRunPath     = "/api/storage/cleanup/run"
)

func withStorage(st *fakeapi.State) {
	st.StorageFiles = []fakeapi.StorageFile{
		{Key: "execution_logs", Bytes: 6 << 20, AgeDays: 200},
		{Key: "execution_logs", Bytes: 2 << 20, AgeDays: 3},
		{Key: "chat_uploads", Bytes: 1 << 20, AgeDays: 120},
		{Key: "workers", Bytes: 3 << 20, AgeDays: 400},
		{Key: "other", Bytes: 512 << 10, AgeDays: 400},
	}
}

func TestStorageShowsUsageBreakdown(t *testing.T) {
	f := open(t, wideW, settings.SectionStorage, withStorage)
	f.wantShown(locales.StorageSettingsUsageDescription(fakeapi.StorageHome),
		locales.StorageSettingsItemsExecutionLogsTitle(), "8 MB", "64%",
		locales.StorageSettingsItemsWorkersTitle(), locales.StorageSettingsItemsWorkersDescription(), "3 MB",
		locales.StorageSettingsItemsChatUploadsTitle(), locales.StorageSettingsItemsDatabaseTitle(),
		locales.StorageSettingsItemsOtherTitle(), "512 KB",
		"12.5 MB", locales.StorageSettingsUsageCleanable())
}

func TestStorageShowsDefaultCleanupSettings(t *testing.T) {
	f := open(t, wideW, settings.SectionStorage, withStorage)
	f.wantShown(locales.StorageSettingsCleanupEnabledTitle(), locales.StorageSettingsCleanupDays(90),
		locales.StorageSettingsRunDescription(90))
	if f.Store.StorageCleanup.Data.Enabled {
		t.Fatal("cleanup is enabled by default")
	}
}

func TestStorageSavesCleanupSettings(t *testing.T) {
	f := open(t, wideW, settings.SectionStorage, withStorage)
	f.clickIn(locales.StorageSettingsCleanupEnabledTitle())
	f.clickIn(locales.StorageSettingsCleanupSave())
	calls := f.Fake.Calls(http.MethodPut, storageCleanupPath)
	if len(calls) != 1 {
		t.Fatalf("cleanup PUTs = %d, want 1", len(calls))
	}
	var body api.StorageCleanup
	if err := json.Unmarshal(calls[0].Body, &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body != (api.StorageCleanup{Enabled: true, RetentionDays: 90}) {
		t.Fatalf("saved %+v, want enabled with 90 days", body)
	}
	if !f.Fake.Snapshot().StorageCleanup.Enabled {
		t.Fatal("the server did not record the settings")
	}
	f.wantShown(locales.StorageSettingsCleanupSaved())
}

func TestStorageRunCleanupAsksFirst(t *testing.T) {
	f := open(t, wideW, settings.SectionStorage, withStorage)
	f.clickIn(locales.StorageSettingsRunAction())
	f.wantShown(locales.StorageSettingsRunConfirmTitle(90), locales.StorageSettingsRunConfirmDescription(90))
	if n := len(f.Fake.Calls(http.MethodPost, storageRunPath)); n != 0 {
		t.Fatalf("cleanup ran %d times before confirming", n)
	}
	f.click(locales.StorageSettingsRunConfirm())
	if n := len(f.Fake.Calls(http.MethodPost, storageRunPath)); n != 1 {
		t.Fatalf("cleanup runs = %d, want 1", n)
	}
	f.wantShown(locales.StorageSettingsRunDone(2, "7 MB"))
	f.wantHidden(locales.StorageSettingsRunConfirmTitle(90))
	if n := len(f.Fake.Calls(http.MethodGet, storageUsagePath)); n < 2 {
		t.Fatalf("usage reads = %d, want a refresh after cleanup", n)
	}
	f.wantShown("5.5 MB")
}

func TestStorageRunCleanupWithNothingToDelete(t *testing.T) {
	f := open(t, wideW, settings.SectionStorage, nil)
	f.clickIn(locales.StorageSettingsRunAction())
	f.click(locales.StorageSettingsRunConfirm())
	f.wantShown(locales.StorageSettingsRunNothing(90))
}

func TestStorageNavEntry(t *testing.T) {
	f := open(t, wideW, settings.SectionSystem, configured)
	f.click(locales.StorageSettingsTitle())
	f.wantShown(locales.StorageSettingsUsageTitle(), locales.StorageSettingsCleanupTitle())
	f.wantHidden(locales.SystemSettingsEngineSectionTitle())
}
