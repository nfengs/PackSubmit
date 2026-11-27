-- 图片统一命名：项目车型-零件名称-图片分类.扩展名
-- 同一 MD5 的图片以最早上传的记录为准，后续记录沿用第一次上传时的名称
CREATE TEMPORARY TABLE tmp_image_names AS
SELECT ranked.md5,
       CONCAT(
         LEFT(
           CONCAT(
             COALESCE(NULLIF(TRIM(p.project_model), ''), '未知车型'), '-',
             COALESCE(NULLIF(TRIM(p.part_name), ''), NULLIF(TRIM(p.part_no), ''), '未知零件'), '-',
             CASE ranked.attach_type
               WHEN 'part' THEN '零件图片'
               WHEN 'inner' THEN '内部排列'
               WHEN 'final' THEN '整体包装'
               WHEN 'packaging' THEN '包装图片'
               ELSE '其他图片'
             END
           ),
           240
         ),
         '.',
         COALESCE(NULLIF(ranked.file_ext, ''), 'png')
       ) AS file_name
FROM (
  SELECT a.*,
         ROW_NUMBER() OVER (PARTITION BY a.md5 ORDER BY a.created_at ASC, a.id ASC) AS rn
  FROM attachments a
  WHERE a.attach_type IN ('part', 'inner', 'final', 'packaging')
    AND a.proposal_id IS NOT NULL
) ranked
JOIN proposals p ON p.id = ranked.proposal_id
WHERE ranked.rn = 1;

UPDATE attachments a
JOIN tmp_image_names t ON a.md5 = t.md5
SET a.file_name = t.file_name
WHERE a.attach_type IN ('part', 'inner', 'final', 'packaging');

DROP TEMPORARY TABLE tmp_image_names;
