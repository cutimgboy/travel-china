-- name: InsertSecurityEvent :exec
INSERT INTO identity.security_events (id,event_kind,occurred_at,result,reason_code,target_admin_id,actor_admin_id,session_id,request_id,client_ip,user_agent,subject_fingerprint,metadata)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13);
