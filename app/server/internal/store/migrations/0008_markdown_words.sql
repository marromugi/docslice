-- A draft's replies are words on a page only. A note beside a doubt becomes words of its page, after the doubt it was
-- beside; an answer to a doubt, which says nothing without it, goes. Replies already sent stay as they were sent.
CREATE TEMP TABLE doubt_notes AS
SELECT document_id,
    json_extract(reply, '$.page') AS page,
    group_concat(coalesce('「' || nullif(json_extract(reply, '$.what'), '') || '」: ', '') || json_extract(reply, '$.said'), char(10) ORDER BY id) AS said,
    max(updated_at) AS updated_at
FROM feedback_replies
WHERE send_id IS NULL AND json_extract(reply, '$.id') IS NOT NULL AND nullif(json_extract(reply, '$.said'), '') IS NOT NULL
GROUP BY document_id, page;

DELETE FROM feedback_replies WHERE send_id IS NULL AND json_extract(reply, '$.id') IS NOT NULL;

INSERT INTO feedback_replies (document_id, target, reply, updated_at)
SELECT document_id, 'p' || page || ' words', json_object('page', page, 'said', said, 'boxes', json('[]')), updated_at
FROM doubt_notes WHERE true
ON CONFLICT (document_id, target) WHERE send_id IS NULL DO UPDATE SET
    reply = json_set(reply, '$.said', concat_ws(char(10), nullif(json_extract(reply, '$.said'), ''), json_extract(excluded.reply, '$.said'))),
    updated_at = max(updated_at, excluded.updated_at);

UPDATE feedback_replies SET reply = json_object('page', json_extract(reply, '$.page'), 'said', json_extract(reply, '$.said'),
    'lines', json('[]'), 'boxes', json(json_extract(reply, '$.boxes')))
WHERE send_id IS NULL;

DROP TABLE doubt_notes;
