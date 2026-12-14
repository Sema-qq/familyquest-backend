INSERT INTO users (id, login, password_hash, display_name)
VALUES
    (
        '019a2000-0000-7000-8000-000000000001',
        'screen_parent',
        'pbkdf2_sha256$210000$ZmFtaWx5cXVlc3RzZWVkMQ$y8Uzuyuyk0p0ITFI+0BG2Pl+m7T23AAAmMWXIJ1yxzw',
        'Родитель'
    ),
    (
        '019a2000-0000-7000-8000-000000000002',
        'screen_child_arseniy',
        'pbkdf2_sha256$210000$ZmFtaWx5cXVlc3RzZWVkMQ$y8Uzuyuyk0p0ITFI+0BG2Pl+m7T23AAAmMWXIJ1yxzw',
        'Арсений'
    ),
    (
        '019a2000-0000-7000-8000-000000000003',
        'screen_child_alisa',
        'pbkdf2_sha256$210000$ZmFtaWx5cXVlc3RzZWVkMQ$y8Uzuyuyk0p0ITFI+0BG2Pl+m7T23AAAmMWXIJ1yxzw',
        'Алиса'
    )
ON CONFLICT (id) DO UPDATE
SET login = EXCLUDED.login,
    password_hash = EXCLUDED.password_hash,
    display_name = EXCLUDED.display_name,
    updated_at = now();

INSERT INTO families (id, name, timezone, owner_id)
VALUES (
    '019a2000-0000-7000-8000-000000000010',
    'Семья для скриншотов',
    'Asia/Yekaterinburg',
    '019a2000-0000-7000-8000-000000000001'
)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    timezone = EXCLUDED.timezone,
    owner_id = EXCLUDED.owner_id,
    updated_at = now();

INSERT INTO family_members (id, family_id, user_id, role)
VALUES
    (
        '019a2000-0000-7000-8000-000000000011',
        '019a2000-0000-7000-8000-000000000010',
        '019a2000-0000-7000-8000-000000000001',
        'parent'
    ),
    (
        '019a2000-0000-7000-8000-000000000012',
        '019a2000-0000-7000-8000-000000000010',
        '019a2000-0000-7000-8000-000000000002',
        'child'
    ),
    (
        '019a2000-0000-7000-8000-000000000013',
        '019a2000-0000-7000-8000-000000000010',
        '019a2000-0000-7000-8000-000000000003',
        'child'
    )
ON CONFLICT (id) DO UPDATE
SET family_id = EXCLUDED.family_id,
    user_id = EXCLUDED.user_id,
    role = EXCLUDED.role,
    updated_at = now();

INSERT INTO tasks (id, family_id, title, description, points)
VALUES (
    '019a2000-0000-7000-8000-000000000020',
    '019a2000-0000-7000-8000-000000000010',
    'Прочитать 20 страниц',
    'Ежедневное чтение книги',
    10
)
ON CONFLICT (id) DO UPDATE
SET family_id = EXCLUDED.family_id,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    points = EXCLUDED.points,
    updated_at = now();

INSERT INTO seasons (id, family_id, title, starts_at, ends_at, timezone, status, completed_at)
VALUES (
    '019a2000-0000-7000-8000-000000000030',
    '019a2000-0000-7000-8000-000000000010',
    'Учебная неделя',
    '2026-10-01',
    '2026-10-14',
    'Asia/Yekaterinburg',
    'active',
    NULL
)
ON CONFLICT (id) DO UPDATE
SET family_id = EXCLUDED.family_id,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    timezone = EXCLUDED.timezone,
    status = EXCLUDED.status,
    completed_at = EXCLUDED.completed_at,
    updated_at = now();

INSERT INTO season_tasks (id, season_id, task_id, title, description, points, participation_mode)
VALUES (
    '019a2000-0000-7000-8000-000000000040',
    '019a2000-0000-7000-8000-000000000030',
    '019a2000-0000-7000-8000-000000000020',
    'Прочитать 20 страниц',
    'Ежедневное чтение книги',
    10,
    'each_child'
)
ON CONFLICT (id) DO UPDATE
SET season_id = EXCLUDED.season_id,
    task_id = EXCLUDED.task_id,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    points = EXCLUDED.points,
    participation_mode = EXCLUDED.participation_mode,
    updated_at = now();

INSERT INTO season_task_slots (id, season_task_id, position, available_from, available_until)
VALUES
    (
        '019a2000-0000-7000-8000-000000000041',
        '019a2000-0000-7000-8000-000000000040',
        1,
        '2026-10-01',
        '2026-10-01'
    ),
    (
        '019a2000-0000-7000-8000-000000000042',
        '019a2000-0000-7000-8000-000000000040',
        2,
        '2026-10-02',
        '2026-10-02'
    ),
    (
        '019a2000-0000-7000-8000-000000000043',
        '019a2000-0000-7000-8000-000000000040',
        3,
        '2026-10-03',
        '2026-10-03'
    )
ON CONFLICT (id) DO UPDATE
SET season_task_id = EXCLUDED.season_task_id,
    position = EXCLUDED.position,
    available_from = EXCLUDED.available_from,
    available_until = EXCLUDED.available_until,
    updated_at = now();

INSERT INTO task_completions (
    id,
    member_id,
    slot_id,
    performed_on,
    status,
    child_comment,
    parent_comment,
    reviewed_by,
    reviewed_at
)
VALUES (
    '019a2000-0000-7000-8000-000000000050',
    '019a2000-0000-7000-8000-000000000012',
    '019a2000-0000-7000-8000-000000000041',
    '2026-10-01',
    'submitted',
    'Прочитал главу и пересказал',
    '',
    NULL,
    NULL
)
ON CONFLICT (id) DO UPDATE
SET member_id = EXCLUDED.member_id,
    slot_id = EXCLUDED.slot_id,
    performed_on = EXCLUDED.performed_on,
    status = EXCLUDED.status,
    child_comment = EXCLUDED.child_comment,
    parent_comment = EXCLUDED.parent_comment,
    reviewed_by = EXCLUDED.reviewed_by,
    reviewed_at = EXCLUDED.reviewed_at,
    updated_at = now();
