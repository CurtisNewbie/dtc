.bail on

BEGIN;

UPDATE ticket
SET home = 'ticketbox'
WHERE lower(trim(home)) = 'dtc';

UPDATE ticket
SET
	title = replace(replace(replace(title, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	description = replace(replace(replace(description, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	followed_remark = replace(replace(replace(followed_remark, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	done_remark = replace(replace(replace(done_remark, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	comments = replace(replace(replace(comments, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox')
WHERE lower(title) LIKE '%dtc%'
	OR lower(description) LIKE '%dtc%'
	OR lower(followed_remark) LIKE '%dtc%'
	OR lower(done_remark) LIKE '%dtc%'
	OR lower(comments) LIKE '%dtc%';

UPDATE home_option
SET
	name = replace(replace(replace(name, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	name_folded = replace(replace(replace(name_folded, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	absolute_path = replace(replace(replace(absolute_path, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox'),
	extra_prompt = replace(replace(replace(extra_prompt, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox')
WHERE lower(name) LIKE '%dtc%'
	OR lower(name_folded) LIKE '%dtc%'
	OR lower(absolute_path) LIKE '%dtc%'
	OR lower(extra_prompt) LIKE '%dtc%';

UPDATE ticket_edit
SET payload = replace(replace(replace(payload, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox')
WHERE lower(payload) LIKE '%dtc%';

UPDATE new_ticket_edit
SET payload = replace(replace(replace(payload, 'DTC', 'TICKETBOX'), 'Dtc', 'Ticketbox'), 'dtc', 'ticketbox')
WHERE lower(payload) LIKE '%dtc%';

COMMIT;
