UPDATE LeagueSpecialSessions SET TurnsBetweenSessions=CAST(TurnsBetweenSessions*0.75 AS INTEGER) WHERE TurnsBetweenSessions>4;
