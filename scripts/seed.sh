#!/bin/bash
ENDPOINT="${AWS_ENDPOINT:-http://localhost:4566}"
QUEUE_URL="$ENDPOINT/000000000000/raw-events"

send() {
  aws --endpoint-url=$ENDPOINT sqs send-message \
    --queue-url "$QUEUE_URL" \
    --message-body "$1" > /dev/null
  echo "✓ $2"
}

echo "=== Enviando mensagens ==="

send '{"event_id":"11111111-1111-1111-1111-111111111111","developer_id":"dev-alice","metric_type":"commits","value":5,"repository":"org/api","timestamp":"2026-04-15T09:00:00Z"}' "alice/commits/5"
send '{"event_id":"22222222-2222-2222-2222-222222222222","developer_id":"dev-alice","metric_type":"pull_requests","value":2,"repository":"org/api","timestamp":"2026-04-15T10:00:00Z"}' "alice/pull_requests/2"
send '{"event_id":"33333333-3333-3333-3333-333333333333","developer_id":"dev-alice","metric_type":"review_time_minutes","value":45,"repository":"org/api","timestamp":"2026-04-15T11:00:00Z"}' "alice/review_time/45"
send '{"event_id":"44444444-4444-4444-4444-444444444444","developer_id":"dev-bob","metric_type":"commits","value":12,"repository":"org/frontend","timestamp":"2026-04-15T09:30:00Z"}' "bob/commits/12"
send '{"event_id":"55555555-5555-5555-5555-555555555555","developer_id":"dev-bob","metric_type":"pull_requests","value":3,"repository":"org/frontend","timestamp":"2026-04-15T10:30:00Z"}' "bob/pull_requests/3"
send '{"event_id":"66666666-6666-6666-6666-666666666666","developer_id":"dev-bob","metric_type":"review_time_minutes","value":90,"repository":"org/frontend","timestamp":"2026-04-15T11:30:00Z"}' "bob/review_time/90"
send '{"event_id":"77777777-7777-7777-7777-777777777777","developer_id":"dev-carol","metric_type":"commits","value":8,"repository":"org/backend","timestamp":"2026-04-15T08:00:00Z"}' "carol/commits/8"
send '{"event_id":"88888888-8888-8888-8888-888888888888","developer_id":"dev-carol","metric_type":"commits","value":3,"repository":"org/infra","timestamp":"2026-04-15T14:00:00Z"}' "carol/commits/3"
send '{"event_id":"99999999-9999-9999-9999-999999999999","developer_id":"dev-carol","metric_type":"review_time_minutes","value":120,"repository":"org/backend","timestamp":"2026-04-15T15:00:00Z"}' "carol/review_time/120"
send '{"event_id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","developer_id":"dev-dave","metric_type":"commits","value":1,"repository":"org/docs","timestamp":"2026-04-15T16:00:00Z"}' "dave/commits/1"
send '{"event_id":"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb","developer_id":"dev-dave","metric_type":"pull_requests","value":1,"repository":"org/docs","timestamp":"2026-04-15T17:00:00Z"}' "dave/pull_requests/1"
send '{"event_id":"cccccccc-cccc-cccc-cccc-cccccccccccc","developer_id":"dev-alice","metric_type":"commits","value":10,"repository":"org/mobile","timestamp":"2026-04-14T09:00:00Z"}' "alice/commits/10"
send '{"event_id":"dddddddd-dddd-dddd-dddd-dddddddddddd","developer_id":"dev-alice","metric_type":"review_time_minutes","value":30,"repository":"org/mobile","timestamp":"2026-04-14T10:00:00Z"}' "alice/review_time/30"
send '{"event_id":"eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee","developer_id":"dev-bob","metric_type":"commits","value":7,"repository":"org/api","timestamp":"2026-04-14T09:00:00Z"}' "bob/commits/7"
send '{"event_id":"ffffffff-ffff-ffff-ffff-ffffffffffff","developer_id":"dev-carol","metric_type":"pull_requests","value":5,"repository":"org/backend","timestamp":"2026-04-14T11:00:00Z"}' "carol/pull_requests/5"
send '{"event_id":"00000000-0000-0000-0000-000000000001","developer_id":"dev-eve","metric_type":"commits","value":20,"repository":"org/data","timestamp":"2026-04-15T08:00:00Z"}' "eve/commits/20"
send '{"event_id":"00000000-0000-0000-0000-000000000002","developer_id":"dev-eve","metric_type":"review_time_minutes","value":0,"repository":"org/data","timestamp":"2026-04-15T09:00:00Z"}' "eve/review_time/0"

echo "--- Inválidas (vão para DLQ) ---"
send '{"event_id":"nao-e-uuid","developer_id":"dev-alice","metric_type":"commits","value":5,"repository":"org/api","timestamp":"2026-04-15T09:00:00Z"}' "INVÁLIDA: event_id"
send '{"event_id":"00000000-0000-0000-0000-000000000010","developer_id":"dev-bob","metric_type":"deploys","value":3,"repository":"org/api","timestamp":"2026-04-15T09:00:00Z"}' "INVÁLIDA: metric_type"
send '{"event_id":"00000000-0000-0000-0000-000000000011","developer_id":"dev-carol","metric_type":"commits","value":-1,"repository":"org/api","timestamp":"2026-04-15T09:00:00Z"}' "INVÁLIDA: value negativo"

echo "--- Duplicadas (teste idempotência) ---"
send '{"event_id":"11111111-1111-1111-1111-111111111111","developer_id":"dev-alice","metric_type":"commits","value":5,"repository":"org/api","timestamp":"2026-04-15T09:00:00Z"}' "DUPLICADA: alice"
send '{"event_id":"44444444-4444-4444-4444-444444444444","developer_id":"dev-bob","metric_type":"commits","value":12,"repository":"org/frontend","timestamp":"2026-04-15T09:30:00Z"}' "DUPLICADA: bob"

echo "=== 22 mensagens enviadas ==="