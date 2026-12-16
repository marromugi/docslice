-- A draft's replies on a page's areas and flows become words on the page and on its boxes. What was chosen for a box is
-- written out in its words, and so is the flow a reply was on (the K of WORK/pN/flow_K.json). Replies already sent stay as they were sent.
CREATE TEMP TABLE page_words AS
SELECT document_id, id, updated_at,
    json_extract(reply, '$.page') AS page,
    json_extract(reply, '$.boxes') IS NOT NULL AS with_boxes,
    (SELECT json_group_array(json_object('at', json_extract(b.value, '$.at'), 'said', concat_ws(' / ',
            nullif(json_extract(b.value, '$.kind'), '?'),
            json_extract(b.value, '$.as') || ' ' || json_extract(b.value, '$.to')
                || coalesce(' (' || json_extract(b.value, '$.toArea.kind') || ' ' || json_extract(b.value, '$.toArea.box') || ')', ''),
            nullif(json_extract(b.value, '$.said'), ''),
            json_extract(b.value, '$.reshape'))))
        FROM json_each(reply, '$.boxes') AS b) AS boxes,
    concat_ws(char(10),
        coalesce('flow_' || json_extract(reply, '$.flow') || ': ', '') || nullif(json_extract(reply, '$.said'), ''),
        CASE WHEN json_extract(reply, '$.ordered') THEN 'A, B, C… の順に読む' END) AS said
FROM feedback_replies
WHERE send_id IS NULL AND json_extract(reply, '$.id') IS NULL;

DELETE FROM feedback_replies WHERE id IN (SELECT id FROM page_words);

-- The screen's own words for taking back what was sent ask nothing.
DELETE FROM page_words WHERE with_boxes AND boxes = '[]' AND said IN ('', '前に送ったこのページの領域への指摘は、すべて取り消す');

INSERT INTO feedback_replies (document_id, target, reply, updated_at)
SELECT document_id, 'p' || page || ' words',
    json_object('page', page, 'said', coalesce(group_concat(nullif(said, ''), char(10)), ''), 'boxes', json(coalesce(max(CASE WHEN with_boxes THEN boxes END), '[]'))),
    max(updated_at)
FROM (SELECT * FROM page_words ORDER BY document_id, page, with_boxes DESC, id)
GROUP BY document_id, page;

DROP TABLE page_words;
