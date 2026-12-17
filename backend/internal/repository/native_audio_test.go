package repository

import (
	"context"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestNativeAudioSchedulerSnapshot(t *testing.T) {
	fields := map[string]any{"native_audio": map[string]any{"status": "supported", "binding": "fixture"}, "arbitrary": true}
	require.Equal(t, fields["native_audio"], filterSchedulerExtra(fields)["native_audio"])
	require.Equal(t, "a", filterSchedulerCredentials(map[string]any{"chatgpt_account_id": "a"})["chatgpt_account_id"])
	require.True(t, shouldEnqueueSchedulerOutboxForExtraUpdates(fields))
	require.Equal(t, map[string]any{"arbitrary": true}, withoutNativeAudioState(fields))
	require.Contains(t, fields, "native_audio")
}

func TestNativeAudioObservationUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })
	repo := newAccountRepositoryWithSQL(client, db, nil)
	ctx := context.Background()
	require.NoError(t, repo.UpdateExtra(ctx, 27, map[string]any{"native_audio": map[string]any{"status": "supported"}}))
	for _, rows := range []int64{0, 1} {
		mock.ExpectBegin()
		mock.ExpectExec(`(?s)UPDATE accounts SET extra = .*native_audio,checked_at.*native_audio,status.*unsupported`).
			WithArgs(sqlmock.AnyArg(), int64(27)).WillReturnResult(sqlmock.NewResult(0, rows))
		if rows == 0 {
			mock.ExpectRollback()
		} else {
			mock.ExpectExec("INSERT INTO scheduler_outbox").WithArgs(service.SchedulerOutboxEventAccountChanged, int64(27), nil, nil, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectCommit()
		}
		require.NoError(t, repo.UpdateExtra(ctx, 27, map[string]any{"native_audio": service.NativeAudioState{Status: "unsupported", HTTPStatus: 400, CheckedAt: 100, ExpiresAt: 600}}))
		require.NoError(t, mock.ExpectationsWereMet())
	}
}
