-- 调度桌整场汇总。两张表均已限定当晚场次。
SELECT 100.0 * COUNT(DISTINCT a.cue) / COUNT(DISTINCT p.cue) AS ready_pct
FROM plan AS p
LEFT JOIN gateway AS a ON a.room = p.room AND a.cue = p.cue
WHERE p.required = 1;
