-- 图片统一命名：项目车型-零件名称-图片分类.扩展名
-- 同一 MD5 的图片以最早上传的记录为准，后续记录沿用第一次上传时的名称
-- 使用相关子查询而非窗口函数，兼容 MySQL 5.7
CREATE TEMPORARY TABLE tmp_image_names AS
SELECT a.md5,
       CONCAT(
         LEFT(
           CONCAT(
             COALESCE(NULLIF(TRIM(p.project_model), ''), '未知车型'), '-',
             COALESCE(NULLIF(TRIM(p.part_name), ''), NULLIF(TRIM(p.part_no), ''), '未知零件'), '-',
             CASE a.attach_type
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
         COALESCE(NULLIF(a.file_ext, ''), 'png')
       ) AS file_name
FROM attachments a
JOIN proposals p ON p.id = a.proposal_id
WHERE a.attach_type IN ('part', 'inner', 'final', 'packaging')
  AND a.proposal_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1
    FROM attachments b
    WHERE b.md5 = a.md5
      AND b.attach_type IN ('part', 'inner', 'final', 'packaging')
      AND (
        b.created_at < a.created_at
        OR (b.created_at = a.created_at AND b.id < a.id)
      )
  );

UPDATE attachments a
JOIN tmp_image_names t ON a.md5 = t.md5
SET a.file_name = t.file_name
WHERE a.attach_type IN ('part', 'inner', 'final', 'packaging');

DROP TEMPORARY TABLE tmp_image_names;
