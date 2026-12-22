-- Heirs of the teams that no longer exist (issue #137) on a database created before the table existed.
-- Run it before deploying the API that reads it: without the table, the team list, a team's history
-- and the head-to-head answer 500.
BEGIN;
CREATE TABLE team_heir (
    team_id bigint NOT NULL,
    heir_team_id bigint NOT NULL,
    CONSTRAINT team_heir_pkey PRIMARY KEY (team_id)
);
CREATE INDEX idx_team_heir_heir ON team_heir (heir_team_id);
-- Teams that no longer exist and the one that inherits their matches: the last
-- of BeneficiaryTeamIds in FIFA's GET /teams/{id}?includeInheritance=true
-- (2026-12-22). Extinct youth teams have no heir there.
INSERT INTO team_heir (team_id, heir_team_id) VALUES
    (44023, 43948), -- Germany FR, Germany
    (43975, 1902465), -- Yugoslavia, Serbia
    (1890244, 1902465), -- Serbia and Montenegro, Serbia
    (44026, 43965), -- Soviet Union, Russia
    (20005, 43965), -- CIS, Russia
    (44025, 43995), -- Czechoslovakia, Czechia
    (1887823, 43995), -- RCS, Czechia
    (43890, 20014), -- Zaire, Congo DR
    (1900949, 20014), -- Congo-Kinshasa, Congo DR
    (44031, 43816), -- Dutch East Indies, Indonesia
    (1896932, 43953), -- Irish Free State, Republic of Ireland
    (1896930, 43952), -- Ireland, Northern Ireland
    (1895294, 43845), -- Dahomey, Benin
    (1895300, 43847), -- Upper Volta, Burkina Faso
    (1895298, 43892), -- Rhodesia, Zimbabwe
    (43912, 1895293), -- Netherlands Antilles, Curaçao
    (1951313, 43812), -- Republic of China, China PR
    (1919645, 43813), -- Taiwan, Chinese Taipei
    (43983, 1882637), -- Western Samoa, Samoa
    (1895291, 43829), -- Burma, Myanmar
    (1889915, 43946), -- France B, France
    (1888020, 1882879), -- Germany FR, Germany (women)
    (1889079, 1883727), -- Soviet Union, Russia (women)
    (1887824, 1883727), -- CIS, Russia (women)
    (1887822, 1884878), -- RCS, Czechia (women)
    (1888947, 1885039); -- Western Samoa, Samoa (women)
COMMIT;
