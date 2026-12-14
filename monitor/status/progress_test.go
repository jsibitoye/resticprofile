package status

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/creativeprojects/resticprofile/config"
	"github.com/creativeprojects/resticprofile/constants"
	"github.com/creativeprojects/resticprofile/monitor"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProgressNoStatusFile(t *testing.T) {
	filename := "TestProgressNoStatusFile.json"
	profileName := "profileName"

	fs := afero.NewMemMapFs()
	status := newAferoStatus(fs, filename)
	profile := &config.Profile{
		Name:   profileName,
		Backup: &config.BackupSection{},
	}
	p := NewProgress(profile, status)
	p.Summary(constants.CommandBackup, monitor.Summary{}, "", nil)

	exists, err := afero.Exists(fs, filename)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestProgressSuccess(t *testing.T) {
	filename := "TestProgressSuccess.json"
	profileName := "profileName"

	fs := afero.NewMemMapFs()
	status := newAferoStatus(fs, filename)
	profile := &config.Profile{
		Name:       profileName,
		StatusFile: filename,
		Backup:     &config.BackupSection{},
	}
	p := NewProgress(profile, status)
	p.Summary(constants.CommandBackup, monitor.Summary{}, "", nil)

	exists, err := afero.Exists(fs, filename)
	require.NoError(t, err)
	assert.True(t, exists)

	status = newAferoStatus(fs, filename).Load()
	assert.True(t, status.Profiles[profileName].Backup.Success)
	assert.Empty(t, status.Profiles[profileName].Backup.Error)
	assert.Empty(t, status.Profiles[profileName].Backup.Stderr)
}

func TestProgressCopy(t *testing.T) {
	fs := afero.NewMemMapFs()
	profile := &config.Profile{Name: "daily", StatusFile: "status.json"}
	progress := NewProgress(profile, newAferoStatus(fs, profile.StatusFile))
	progress.Summary(constants.CommandBackup, monitor.Summary{Duration: time.Minute}, "", nil)

	readCopy := func() CommandStatus {
		t.Helper()
		data, err := afero.ReadFile(fs, profile.StatusFile)
		require.NoError(t, err)
		var status struct {
			Profiles map[string]map[string]CommandStatus `json:"profiles"`
		}
		require.NoError(t, json.Unmarshal(data, &status))
		commands := status.Profiles[profile.Name]
		assert.True(t, commands["backup"].Success)
		assert.Equal(t, int64(60), commands["backup"].Duration)
		require.Contains(t, commands, "copy")
		return commands["copy"]
	}

	progress.Summary(constants.CommandCopy, monitor.Summary{Duration: 1500 * time.Millisecond}, "missing repository", errors.New("copy failed"))
	failed := readCopy()
	assert.False(t, failed.Success)
	assert.NotZero(t, failed.Time)
	assert.Equal(t, int64(2), failed.Duration)
	assert.Equal(t, "copy failed", failed.Error)
	assert.Equal(t, "missing repository", failed.Stderr)

	progress.Summary(constants.CommandCopy, monitor.Summary{Duration: 5 * time.Second}, "", nil)
	recovered := readCopy()
	assert.True(t, recovered.Success)
	assert.NotZero(t, recovered.Time)
	assert.Equal(t, int64(5), recovered.Duration)
	assert.Empty(t, recovered.Error)
	assert.Empty(t, recovered.Stderr)
}

func TestProgressError(t *testing.T) {
	filename := "TestProgressError.json"
	profileName := "profileName"
	message := "something unexpected happened"
	stderr := "blah blah blah"

	fs := afero.NewMemMapFs()
	status := newAferoStatus(fs, filename)
	profile := &config.Profile{
		Name:       profileName,
		StatusFile: filename,
		Backup:     &config.BackupSection{},
	}
	p := NewProgress(profile, status)
	p.Summary(constants.CommandBackup, monitor.Summary{}, stderr, errors.New(message))

	exists, err := afero.Exists(fs, filename)
	require.NoError(t, err)
	assert.True(t, exists)

	status = newAferoStatus(fs, filename).Load()
	assert.False(t, status.Profiles[profileName].Backup.Success)
	assert.Equal(t, message, status.Profiles[profileName].Backup.Error)
	assert.Equal(t, stderr, status.Profiles[profileName].Backup.Stderr)
}

func TestProgressWarningAsSuccess(t *testing.T) {
	filename := "TestProgressWarningAsSuccess.json"
	profileName := "profileName"
	stderr := "blah blah blah"

	fs := afero.NewMemMapFs()
	status := newAferoStatus(fs, filename)
	profile := &config.Profile{
		Name:       profileName,
		StatusFile: filename,
		Backup: &config.BackupSection{
			NoErrorOnWarning: true,
		},
	}
	p := NewProgress(profile, status)
	p.Summary(constants.CommandBackup, monitor.Summary{}, stderr, &monitor.InternalWarningError{})

	exists, err := afero.Exists(fs, filename)
	require.NoError(t, err)
	assert.True(t, exists)

	status = newAferoStatus(fs, filename).Load()
	assert.True(t, status.Profiles[profileName].Backup.Success)
	assert.Empty(t, status.Profiles[profileName].Backup.Error)
	assert.Equal(t, stderr, status.Profiles[profileName].Backup.Stderr)
}

func TestProgressWarningAsError(t *testing.T) {
	filename := "TestProgressWarningAsError.json"
	profileName := "profileName"
	stderr := "blah blah blah"

	fs := afero.NewMemMapFs()
	status := newAferoStatus(fs, filename)
	profile := &config.Profile{
		Name:       profileName,
		StatusFile: filename,
		Backup: &config.BackupSection{
			NoErrorOnWarning: false,
		},
	}
	p := NewProgress(profile, status)
	p.Summary(constants.CommandBackup, monitor.Summary{}, stderr, &monitor.InternalWarningError{})

	exists, err := afero.Exists(fs, filename)
	require.NoError(t, err)
	assert.True(t, exists)

	status = newAferoStatus(fs, filename).Load()
	assert.False(t, status.Profiles[profileName].Backup.Success)
	assert.Equal(t, "internal warning", status.Profiles[profileName].Backup.Error)
	assert.Equal(t, stderr, status.Profiles[profileName].Backup.Stderr)
}
