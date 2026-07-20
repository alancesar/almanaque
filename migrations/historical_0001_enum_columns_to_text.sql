-- migrations/0001_enum_columns_to_text.sql
--
-- Converts every pkg/football enum-backed column from bigint to text,
-- storing each enum's String() output literally instead of the raw FIFA
-- number. Lookup tables + joins were rejected as over-engineering for this
-- project's size.
--
-- Every CASE mirrors the enum's String() switch in pkg/football exactly,
-- including its `default: return "Unknown"` branch, so this covers the
-- full defined range of each type, not just values observed in production
-- today. All 20 columns below are currently NULL-free and NOT constrained
-- NOT NULL; the ELSE catch-all also safely absorbs a NULL defensively
-- (a NULL compared in a CASE ... WHEN always falls through to ELSE).
--
-- Take a pg_dump backup before running. Not reversible without it.
--
-- Run against the running compose stack, e.g.:
--   docker exec -i fifa-dataset-postgres-1 pg_dump -U fifa -d fifa > backup-before-enum-migration.sql
--   docker exec -i fifa-dataset-postgres-1 psql -U fifa -d fifa < migrations/0001_enum_columns_to_text.sql
-- Stop the consumer/producer first, and deploy the updated Go binary only
-- after this script has run.

BEGIN;

-- competition.gender, team.gender -- pkg/football.Gender (competition.go)
ALTER TABLE competition ALTER COLUMN gender TYPE text USING (
	CASE gender
		WHEN 1 THEN 'Male'
		WHEN 2 THEN 'Female'
		ELSE 'Unknown'
	END
);

ALTER TABLE team ALTER COLUMN gender TYPE text USING (
	CASE gender
		WHEN 1 THEN 'Male'
		WHEN 2 THEN 'Female'
		ELSE 'Unknown'
	END
);

-- team.type -- pkg/football.TeamType (team.go)
ALTER TABLE team ALTER COLUMN type TYPE text USING (
	CASE type
		WHEN 0 THEN 'Club'
		WHEN 1 THEN 'National'
		WHEN 3 THEN 'Other'
		ELSE 'Unknown'
	END
);

-- stage.type -- pkg/football.StageType (stage.go)
ALTER TABLE stage ALTER COLUMN type TYPE text USING (
	CASE type
		WHEN 0 THEN 'Knockout'
		WHEN 1 THEN 'GroupStage'
		WHEN 2 THEN 'League'
		ELSE 'Unknown'
	END
);

-- match.match_status -- pkg/football.MatchStatus (match.go)
ALTER TABLE match ALTER COLUMN match_status TYPE text USING (
	CASE match_status
		WHEN 0 THEN 'Played'
		WHEN 1 THEN 'ToBePlayed'
		WHEN 3 THEN 'Live'
		WHEN 4 THEN 'Abandoned'
		WHEN 7 THEN 'Postponed'
		WHEN 8 THEN 'Cancelled'
		WHEN 9 THEN 'Forfeited'
		WHEN 10 THEN 'Delayed'
		WHEN 11 THEN 'Interruption'
		WHEN 12 THEN 'LineUps'
		WHEN 13 THEN 'Rescheduled'
		WHEN 99 THEN 'Suspended'
		ELSE 'Unknown'
	END
);

-- match.result_type -- pkg/football.ResultType (match.go)
ALTER TABLE match ALTER COLUMN result_type TYPE text USING (
	CASE result_type
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'NormalResult'
		WHEN 2 THEN 'PenaltyShootout'
		WHEN 3 THEN 'ExtraTime'
		WHEN 4 THEN 'Aggregated'
		WHEN 5 THEN 'AggregatedExtraTime'
		WHEN 6 THEN 'AwayGoal'
		WHEN 7 THEN 'AwayGoalExtraTime'
		WHEN 8 THEN 'GoldenGoal'
		WHEN 9 THEN 'SilverGoal'
		WHEN 10 THEN 'TossOfCoin'
		WHEN 11 THEN 'Forfeit'
		WHEN 12 THEN 'Awarded'
		ELSE 'Unknown'
	END
);

-- referee.role -- pkg/football.RefereeRole (referee.go)
ALTER TABLE referee ALTER COLUMN role TYPE text USING (
	CASE role
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Referee'
		WHEN 2 THEN 'AssistantReferee'
		WHEN 3 THEN 'VideoAssistantReferee'
		WHEN 4 THEN 'ReserveReferee'
		WHEN 5 THEN 'AssistantVideoAssistantReferee'
		WHEN 6 THEN 'OffsideVideoAssistantReferee'
		WHEN 7 THEN 'SupportVideoAssistantReferee'
		WHEN 8 THEN 'BeachSoccerReferee'
		WHEN 9 THEN 'SecondReferee'
		WHEN 10 THEN 'ThirdReferee'
		WHEN 11 THEN 'Timekeeper'
		WHEN 12 THEN 'FutsalReferee'
		WHEN 13 THEN 'FutsalWomenReferee'
		WHEN 14 THEN 'WomenReferee'
		WHEN 15 THEN 'WomenAssistantReferee'
		WHEN 16 THEN 'VideoMatchOfficial'
		ELSE 'Unknown'
	END
);

-- squad_player.position, match_player.position,
-- match_substitution.substitute_position -- pkg/football.PlayerPosition (squad.go)
ALTER TABLE squad_player ALTER COLUMN position TYPE text USING (
	CASE position
		WHEN 0 THEN 'Goalkeeper'
		WHEN 1 THEN 'Defender'
		WHEN 2 THEN 'Midfielder'
		WHEN 3 THEN 'Forward'
		WHEN 4 THEN 'Unknown'
		WHEN 5 THEN 'Wing'
		WHEN 6 THEN 'Pivot'
		WHEN 7 THEN 'VAR'
		WHEN 8 THEN 'Substitute'
		ELSE 'Unknown'
	END
);

ALTER TABLE match_player ALTER COLUMN position TYPE text USING (
	CASE position
		WHEN 0 THEN 'Goalkeeper'
		WHEN 1 THEN 'Defender'
		WHEN 2 THEN 'Midfielder'
		WHEN 3 THEN 'Forward'
		WHEN 4 THEN 'Unknown'
		WHEN 5 THEN 'Wing'
		WHEN 6 THEN 'Pivot'
		WHEN 7 THEN 'VAR'
		WHEN 8 THEN 'Substitute'
		ELSE 'Unknown'
	END
);

ALTER TABLE match_substitution ALTER COLUMN substitute_position TYPE text USING (
	CASE substitute_position
		WHEN 0 THEN 'Goalkeeper'
		WHEN 1 THEN 'Defender'
		WHEN 2 THEN 'Midfielder'
		WHEN 3 THEN 'Forward'
		WHEN 4 THEN 'Unknown'
		WHEN 5 THEN 'Wing'
		WHEN 6 THEN 'Pivot'
		WHEN 7 THEN 'VAR'
		WHEN 8 THEN 'Substitute'
		ELSE 'Unknown'
	END
);

-- match_timeline.period, match_goal.period, match_booking.period,
-- match_substitution.period -- pkg/football.MatchPeriod (timeline.go)
ALTER TABLE match_timeline ALTER COLUMN period TYPE text USING (
	CASE period
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Scheduled'
		WHEN 2 THEN 'PreMatch'
		WHEN 3 THEN 'FirstHalf'
		WHEN 4 THEN 'HalfTime'
		WHEN 5 THEN 'SecondHalf'
		WHEN 6 THEN 'ExtraTime'
		WHEN 7 THEN 'ExtraFirstHalf'
		WHEN 8 THEN 'ExtraHalfTime'
		WHEN 9 THEN 'ExtraSecondHalf'
		WHEN 10 THEN 'FullTime'
		WHEN 11 THEN 'PenaltyShootout'
		WHEN 12 THEN 'PostMatch'
		WHEN 13 THEN 'Abandoned'
		WHEN 14 THEN 'ThirdHalf'
		WHEN 15 THEN 'BreakSecondHalf'
		WHEN 16 THEN 'PrePenaltyShootout'
		WHEN 17 THEN 'PreExtraTime'
		ELSE 'Unknown'
	END
);

ALTER TABLE match_goal ALTER COLUMN period TYPE text USING (
	CASE period
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Scheduled'
		WHEN 2 THEN 'PreMatch'
		WHEN 3 THEN 'FirstHalf'
		WHEN 4 THEN 'HalfTime'
		WHEN 5 THEN 'SecondHalf'
		WHEN 6 THEN 'ExtraTime'
		WHEN 7 THEN 'ExtraFirstHalf'
		WHEN 8 THEN 'ExtraHalfTime'
		WHEN 9 THEN 'ExtraSecondHalf'
		WHEN 10 THEN 'FullTime'
		WHEN 11 THEN 'PenaltyShootout'
		WHEN 12 THEN 'PostMatch'
		WHEN 13 THEN 'Abandoned'
		WHEN 14 THEN 'ThirdHalf'
		WHEN 15 THEN 'BreakSecondHalf'
		WHEN 16 THEN 'PrePenaltyShootout'
		WHEN 17 THEN 'PreExtraTime'
		ELSE 'Unknown'
	END
);

ALTER TABLE match_booking ALTER COLUMN period TYPE text USING (
	CASE period
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Scheduled'
		WHEN 2 THEN 'PreMatch'
		WHEN 3 THEN 'FirstHalf'
		WHEN 4 THEN 'HalfTime'
		WHEN 5 THEN 'SecondHalf'
		WHEN 6 THEN 'ExtraTime'
		WHEN 7 THEN 'ExtraFirstHalf'
		WHEN 8 THEN 'ExtraHalfTime'
		WHEN 9 THEN 'ExtraSecondHalf'
		WHEN 10 THEN 'FullTime'
		WHEN 11 THEN 'PenaltyShootout'
		WHEN 12 THEN 'PostMatch'
		WHEN 13 THEN 'Abandoned'
		WHEN 14 THEN 'ThirdHalf'
		WHEN 15 THEN 'BreakSecondHalf'
		WHEN 16 THEN 'PrePenaltyShootout'
		WHEN 17 THEN 'PreExtraTime'
		ELSE 'Unknown'
	END
);

ALTER TABLE match_substitution ALTER COLUMN period TYPE text USING (
	CASE period
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Scheduled'
		WHEN 2 THEN 'PreMatch'
		WHEN 3 THEN 'FirstHalf'
		WHEN 4 THEN 'HalfTime'
		WHEN 5 THEN 'SecondHalf'
		WHEN 6 THEN 'ExtraTime'
		WHEN 7 THEN 'ExtraFirstHalf'
		WHEN 8 THEN 'ExtraHalfTime'
		WHEN 9 THEN 'ExtraSecondHalf'
		WHEN 10 THEN 'FullTime'
		WHEN 11 THEN 'PenaltyShootout'
		WHEN 12 THEN 'PostMatch'
		WHEN 13 THEN 'Abandoned'
		WHEN 14 THEN 'ThirdHalf'
		WHEN 15 THEN 'BreakSecondHalf'
		WHEN 16 THEN 'PrePenaltyShootout'
		WHEN 17 THEN 'PreExtraTime'
		ELSE 'Unknown'
	END
);

-- match_timeline.type -- pkg/football.EventType (timeline.go)
ALTER TABLE match_timeline ALTER COLUMN type TYPE text USING (
	CASE type
		WHEN 0 THEN 'Goal'
		WHEN 1 THEN 'Assist'
		WHEN 2 THEN 'YellowCard'
		WHEN 3 THEN 'RedCard'
		WHEN 4 THEN 'Red2Yellow'
		WHEN 5 THEN 'Substitution'
		WHEN 6 THEN 'Penalty'
		WHEN 7 THEN 'StartTime'
		WHEN 8 THEN 'EndTime'
		WHEN 9 THEN 'PauseTime'
		WHEN 10 THEN 'ResumeTime'
		WHEN 11 THEN 'Suspension'
		WHEN 12 THEN 'Shot'
		WHEN 13 THEN 'BigChance'
		WHEN 14 THEN 'FreeKick'
		WHEN 15 THEN 'Offside'
		WHEN 16 THEN 'Corner'
		WHEN 17 THEN 'Save'
		WHEN 18 THEN 'Foul'
		WHEN 19 THEN 'TossCoin'
		WHEN 20 THEN 'Dribbling'
		WHEN 21 THEN 'Skill'
		WHEN 22 THEN 'Tackle'
		WHEN 23 THEN 'DroppedBall'
		WHEN 24 THEN 'ThrowIn'
		WHEN 25 THEN 'Clearance'
		WHEN 26 THEN 'EndMatch'
		WHEN 27 THEN 'AerialDuel'
		WHEN 28 THEN 'BallOut'
		WHEN 29 THEN 'Punch'
		WHEN 30 THEN 'Claim'
		WHEN 31 THEN 'TimeOut'
		WHEN 32 THEN 'HitBar'
		WHEN 33 THEN 'HitPost'
		WHEN 34 THEN 'OwnGoal'
		WHEN 35 THEN 'PenaltyShootOut'
		WHEN 36 THEN 'SecondPenalty'
		WHEN 37 THEN 'HandBall'
		WHEN 38 THEN 'Simulation'
		WHEN 39 THEN 'GoalFromFreeKick'
		WHEN 40 THEN 'GoalFromIndirectKick'
		WHEN 41 THEN 'GoalFromPenalty'
		WHEN 42 THEN 'GoalFromSecondPenalty'
		WHEN 43 THEN 'GoalOverhead'
		WHEN 44 THEN 'HitBarFromFreeKick'
		WHEN 45 THEN 'HitBarFromIndirectKick'
		WHEN 46 THEN 'HitBarFromPenalty'
		WHEN 47 THEN 'HitBarFromSecondPenalty'
		WHEN 48 THEN 'HitBarOverhead'
		WHEN 49 THEN 'HitPostFromFreeKick'
		WHEN 50 THEN 'HitPostFromIndirectKick'
		WHEN 51 THEN 'HitPostFromPenalty'
		WHEN 52 THEN 'HitPostFromSecondPenalty'
		WHEN 53 THEN 'HitPostOverhead'
		WHEN 54 THEN 'ShotFromIndirectKick'
		WHEN 55 THEN 'ShotFromPenalty'
		WHEN 56 THEN 'ShotOverhead'
		WHEN 57 THEN 'SaveByGoalKeeper'
		WHEN 58 THEN 'SaveFromFreeKick'
		WHEN 59 THEN 'SaveFromIndirectKick'
		WHEN 60 THEN 'SaveFromPenalty'
		WHEN 61 THEN 'SaveFromSecondPenalty'
		WHEN 62 THEN 'SaveOverhead'
		WHEN 63 THEN 'BallOutFromFreeKick'
		WHEN 64 THEN 'BallOutFromIndirectKick'
		WHEN 65 THEN 'BallOutFromPenalty'
		WHEN 66 THEN 'BallOutFromSecondPenalty'
		WHEN 67 THEN 'BallOutOverhead'
		WHEN 68 THEN 'EndTimeWithExtra'
		WHEN 69 THEN 'EndTimeWithPSO'
		WHEN 70 THEN 'StartMatch'
		WHEN 71 THEN 'VarNotification'
		WHEN 72 THEN 'FoulCausingPenalty'
		WHEN 75 THEN 'RefereeSubstitution'
		WHEN 76 THEN 'VideoSupport'
		WHEN 77 THEN 'Delay'
		WHEN 78 THEN 'Resume'
		WHEN 79 THEN 'TossCoinBall'
		WHEN 80 THEN 'TossCoinSide'
		WHEN 81 THEN 'TossCoinFirst'
		WHEN 82 THEN 'TossCoinSecond'
		WHEN 83 THEN 'DelayByCooling'
		WHEN 84 THEN 'DelayByFuelling'
		WHEN 85 THEN 'DelayByWeather'
		WHEN 86 THEN 'DelayByMedical'
		WHEN 87 THEN 'DelayBySupport'
		WHEN 1073 THEN 'Card'
		WHEN 1074 THEN 'PlayerOn'
		WHEN 1075 THEN 'PlayerOff'
		WHEN 1076 THEN 'Miss'
		WHEN 1077 THEN 'AttemptSaved'
		WHEN 1078 THEN 'PlayerChangedJerseyNumber'
		WHEN 1079 THEN 'TempGoal'
		WHEN 1080 THEN 'TempAttempt'
		WHEN 1081 THEN 'Postponed'
		WHEN 1082 THEN 'RescindedCard'
		WHEN 1083 THEN 'TempSave'
		WHEN 1084 THEN 'ResumedAfterAbandon'
		WHEN 1085 THEN 'InjuryTimeAnnouncement'
		WHEN 1086 THEN 'DelayedStart'
		WHEN 1087 THEN 'EarlyEnd'
		WHEN 1088 THEN 'DeletedAfterReview'
		WHEN 1089 THEN 'CoachSetup'
		ELSE 'Unknown'
	END
);

-- match_player.status -- pkg/football.MatchPlayerStatus (details.go)
ALTER TABLE match_player ALTER COLUMN status TYPE text USING (
	CASE status
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Start'
		WHEN 2 THEN 'Sub'
		ELSE 'Unknown'
	END
);

-- match_player.field_status -- pkg/football.PlayerFieldStatus (details.go)
ALTER TABLE match_player ALTER COLUMN field_status TYPE text USING (
	CASE field_status
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'In'
		WHEN 2 THEN 'Out'
		ELSE 'Unknown'
	END
);

-- match_goal.type -- pkg/football.GoalType (details.go)
ALTER TABLE match_goal ALTER COLUMN type TYPE text USING (
	CASE type
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Penalty'
		WHEN 2 THEN 'Goal'
		WHEN 3 THEN 'Own'
		WHEN 4 THEN 'SecondPenalty'
		ELSE 'Unknown'
	END
);

-- match_booking.card -- pkg/football.CardType (details.go)
ALTER TABLE match_booking ALTER COLUMN card TYPE text USING (
	CASE card
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Yellow'
		WHEN 2 THEN 'Red'
		WHEN 3 THEN 'DoubleYellow'
		WHEN 4 THEN 'All'
		ELSE 'Unknown'
	END
);

-- match_substitution.reason -- pkg/football.SubstitutionReason (details.go)
ALTER TABLE match_substitution ALTER COLUMN reason TYPE text USING (
	CASE reason
		WHEN 0 THEN 'Unknown'
		WHEN 1 THEN 'Injury'
		WHEN 2 THEN 'Tactical'
		ELSE 'Unknown'
	END
);

COMMIT;
