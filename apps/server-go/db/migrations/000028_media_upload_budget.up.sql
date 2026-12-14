CREATE TABLE media_upload_budget (
    org_id bigint NOT NULL,
    role text NOT NULL,
    subject_id bigint NOT NULL,
    upload_day date NOT NULL,
    uploads bigint NOT NULL CHECK (uploads > 0),
    bytes bigint NOT NULL CHECK (bytes > 0),
    PRIMARY KEY (org_id, role, subject_id)
);
