Persistence Layer Documentation

This document explains the DynamoDB persistence layer in backend-lambda, focusing on the single-table design, the indexes, and how entities and relationships are modeled and queried efficiently.

Overview: Single-Table Design
- Table name: MyArenaTable
- Primary key: composite (PK, SK)
- Secondary key attributes to support GSIs: EntityType, PK2, SK2, and a few projected attributes like Name and Date
- Prefix-based item types: logical entities are differentiated by string prefixes embedded into PK/SK (e.g., LEAGUE#, TEAM#, USER#, GAME#, etc.)

Rationale
- Collocates strongly-related items under shared PK to enable efficient Query operations.
- Uses GSIs to support additional access patterns (by type, by name, by date, by custom composite keys).
- Reduces cross-partition queries and avoids table scans.

Key Attributes and Conventions
- PK: primary partition key, string with prefix pattern. Examples:
  - LEAGUE#<leagueId>
  - TEAM#<teamId>
  - USER#<userId>
  - GAME#<gameId> (for some entity families like favorites)
  - GAMEPOST#<gamePostId>
- SK: primary sort key, string with prefix pattern. Examples:
  - LEAGUE#<leagueId>
  - LEAGUESEASON#<seasonId>
  - TEAM#<teamId>
  - USERPLACE#<placeId>
  - COMMENT#<commentId>
  - FEEDBACK#<userId>#<type>
- EntityType: a synthetic attribute storing the logical type, often combined with a scope to support GSIs. Examples:
  - "LEAGUE", "TEAM", "LEAGUESEASON", "GAME", "USERSETTINGS", "USERFAVTEAM", "USERFAVGAME", "USERFOLLOWS", "GAMEPOST", "COMMENT", "FEEDBACK", "USER_PLACE#<userId>"
- PK2/SK2: alternate key pair for GSI2. Used to support efficient lookups for comments and feedbacks tied to posts.
- Date: RFC3339 string used as a sort key in the EntityTypeDateIndex (time-ordered queries).
- Name: lowercased name used as sort key in EntityTypeNameIndex for alphabetic queries (see ListLeagues).

Global Secondary Indexes (GSIs)
1) EntityTypeIndex
   - PK: EntityType
   - SK: (projection includes PK/SK; SK is not directly constrained in many queries)
   - Usage: Retrieve all items of a given type quickly.
   - Example queries: list leagues, gather all teams, user-favorite maps, follows, etc.

2) EntityTypeNameIndex
   - PK: EntityType
   - SK: Name (string; code uses begins_with for prefix filtering)
   - Usage: Efficiently list items by type sorted by name, with optional name prefix search (case-insensitive approach in code; store lowercase values to align with comparisons).
   - Example: ListLeagues(sortByName=true, namePrefix?="pre").

3) EntityTypeDateIndex
   - PK: EntityType
   - SK: Date (RFC3339 string)
   - Usage: Time window queries (between, ascending/descending). Used for games, game posts, and user places sorted by LastTimeUsed.
   - Examples:
     - SearchGamesByTimeInterval / SearchGamesByTimeIntervalAndSeason
     - SearchGamePostsByUser(s)
     - SearchPlacesByUserOrderedByLastTimeUsed

4) GSI2
   - PK: PK2
   - SK: SK2
   - Usage: Comment/feedback materialized lookups and counts, ordered and filterable by SK2.
   - Examples:
     - GetCommentsByGamePost: PK2 = "COMMENT#GAMEPOST#<postId>", SK2 = Date
     - GetFeedbacksByGamePost: PK2 = "FEEDBACK#GAMEPOST#<postId>", SK2 = "<Type>#<UserId>"

Entity Models and Item Shapes
Note: Each entity may use multiple physical item shapes (one primary, plus additional ones for relationships).

League
- Struct: { ID, Name, Description, Colors, Logo }
- PK = "LEAGUE#" + ID
- SK = "LEAGUE#" + ID
- EntityType = "LEAGUE"
- Indexed by: EntityTypeIndex, EntityTypeNameIndex (Name used for sorting/prefix search)
- Access patterns:
  - Get by ID: GetItem(PK, SK)
  - List by type: Query EntityTypeIndex with EntityType = LEAGUE
  - List by name: Query EntityTypeNameIndex with EntityType = LEAGUE (optionally begins_with(Name, prefix))

LeagueSeason
- Struct: { ID, LeagueID, Name, StartDate, EndDate }
- PK = "LEAGUE#" + LeagueID
- SK = "LEAGUESEASON#" + ID
- EntityType = "LEAGUESEASON"
- Access patterns:
  - For a league: Query table with PK = LEAGUE#<leagueId>, filter SK begins_with("LEAGUESEASON#") or by the query used in GetLeagueSeasons.
  - BatchGet by composite ids ("leagueId#seasonId"): constructs keys (PK=LEAGUE#leagueId, SK=LEAGUESEASON#seasonId) and uses BatchGetItem.
  - Get by ID: GetItem(PK=LEAGUE#leagueId, SK=LEAGUESEASON#seasonId)

Team
- Struct: { ID, Name, Colors, Logo, Code? }
- PK = "TEAM#" + ID
- SK = "TEAM#" + ID
- EntityType = "TEAM"
- Indexed by: EntityTypeIndex, EntityTypeNameIndex (if Name projected/lowercased; naming prefix filters available in GetTeamsByLeagueID/Name paths where applicable)
- Access patterns:
  - Get by ID: GetItem(PK, SK)
  - List by type: Query EntityTypeIndex with EntityType = TEAM

TeamLeagueSeason (stats projection for Team in Season)
- Struct: { TeamID, LeagueSeasonID, Wins, Losses, Ties, PlayedGames }
- Stored as relationship items under team or season scope depending on operation. UpdateTeamStats computes and Upserts these.
- Common pattern: 
  - PK = "TEAM#" + TeamID
  - SK = "LEAGUESEASON#" + <leagueSeasonId>
  - EntityType: "TEAMLEAGUESEASON" (implied by code paths)
- Access patterns:
  - UpdateTeamStats traverses games and writes TeamLeagueSeason stats per team-season pair.
  - BulkGetCurrentLeagueSeason and BulkGetTeamLeagueSeasonId rely on EntityTypeIndex and batching to map teams to seasons.

UserSettings
- Struct: { UserID, OnboardingStatus, ProfileImageId }
- PK = "USER#" + UserID
- SK = "USERSETTINGS#" + UserID
- EntityType = "USERSETTINGS"
- Access patterns:
  - GetOrCreateUserSettings: GetItem then PutItem if missing
  - UpdateUserSettings: UpdateItem on attributes

User Follows
- Struct: { FollowerID, FollowedID, StartDate }
- Primary item:
  - PK = "USER#" + FollowerID
  - SK = "USERFOLLOWS#" + FollowedID
  - EntityType = "USERFOLLOWS"
  - StartDate stored as string; may also be projected in EntityTypeDateIndex where needed
- Access patterns:
  - IsUserFollowing: GetItem(PK, SK)
  - GetUserFollowers / GetUserFollowing: Query EntityTypeIndex on type and filter by FollowerID/FollowedID attributes as required by helper mappers
  - CountUserFollowers / CountUserFollowing: Query EntityTypeIndex Select=COUNT

User Favorite Team
- Struct: { UserID, TeamID }
- PK = "USER#" + UserID
- SK = "USERFAVTEAM#" + TeamID
- EntityType = "USERFAVTEAM"
- Access patterns:
  - IsUserFavoriteTeam: GetItem
  - GetUserFavoriteTeams / GetUserFavoriteTeamsIdMap: Query EntityTypeIndex or by PK then map to team IDs and BatchGet teams as needed

Game
- Struct: { ID, LeagueSeasonID, Date, HomeTeamID, AwayTeamID, Location, HomeScore, AwayScore, Status }
- PK = "LEAGUE#" + <leagueId extracted from LeagueSeasonID>
- SK = "GAME#" + ID
- EntityType = "GAME"
- Date: stored as time and projected as RFC3339 in EntityTypeDateIndex
- Access patterns:
  - GetGameByID: GetItem(PK=LEAGUE#<leagueId>, SK=GAME#<gameId>)
  - GetGamesByLeagueSeason: Query PK=LEAGUE#<leagueId> and filter SK begins_with("GAME#") plus conditions on Date and team filters (uses helper util.GetOnePage with mapper)
  - SearchGamesByTimeInterval / SearchGamesByTimeIntervalAndSeason: Query EntityTypeDateIndex with EntityType="GAME" and Date BETWEEN start/end. Filter by league/season, team IDs, and status when provided; supports ScanIndexForward asc/desc via Order
  - GamesStatsByTimeInterval: Same index to aggregate counts by status
  - SearchGamesByCombinedCriteria: Combines season and time filters using index and in-memory filters for team IDs, supports pagination

User Favorite Game
- Struct: { UserID, GameID }
- PK = "USER#" + UserID
- SK = "USERFAVGAME#" + GameID
- EntityType = "USERFAVGAME"
- Access patterns:
  - IsUserFavoriteGame: GetItem
  - GetUserFavoriteGamesMap: Query favorites then return map[gameId]bool
  - GetUserFavoriteGames: Join favorites with Game items using BatchGet/Query patterns and paginate

Places (UserPlace)
- Struct: { UserId, Id, DisplayName, FormattedAddress, Location, Types, WebsiteUri, Tag, LastTimeUsed, Category }
- PK = "USER#" + <userId>
- SK = "USERPLACE#" + <placeId>
- EntityType = "USER_PLACE#<userId>" (note the user-scoped type string)
- Date attribute is set from LastTimeUsed (RFC3339) to support time ordering
- Access patterns:
  - UpsertUserPlace: PutItem with Date populated for EntityTypeDateIndex
  - GetUserPlaceByID: GetItem(PK, SK)
  - SearchPlacesByUser: Query PK=USER#<userId> and begins_with(SK, USERPLACE#)
  - SearchPlacesByUserOrderedByLastTimeUsed: Query EntityTypeDateIndex with EntityType="USER_PLACE#<userId>" ORDER BY Date desc

Game Posts
- GamePost (primary post entity)
  - Struct: see persistence/game_post.go (GamePost: { ID, GameID, UserID, Note, Winner, Location, Date, Visibility, ... })
  - PK = "USER#" + <userId>
  - SK = "GAMEPOST#" + <gameId>
  - EntityType = "GAMEPOST#<userId>" (user-scoped for date index queries)
  - Date projected (RFC3339) for EntityTypeDateIndex
  - Access patterns:
    - CreateGamePost / UpdateGamePost: PutItem with Date and EntityType populated
    - GetGamePostByUserAndGame: GetItem(PK=USER#<userId>, SK=GAMEPOST#<gameId>)
    - HasPostByUserAndGame: same as existence check
    - GetGamePostsByUser: Query PK=USER#<userId> with SK begins_with(GAMEPOST#)
    - SearchGamePostsByUser: Query EntityTypeDateIndex with EntityType="GAMEPOST#<userId>" and Date BETWEEN...; supports Order asc/desc and pagination
    - SearchGamePostsByUsers: fans-out across multiple userIds leveraging iterator over EntityTypeDateIndex results and merges (with pagination)

- Comment (on GamePost)
  - Struct: { ID(uuid), GamePostID, UserID, Date, Text, ParentID? }
  - PK = "GAMEPOST#" + <gamePostId>
  - SK = "COMMENT#" + <uuid>
  - EntityType = "COMMENT"
  - GSI2:
    - PK2 = "COMMENT#GAMEPOST#" + <gamePostId>
    - SK2 = <Date RFC3339>
  - Access patterns:
    - Create/UpdateComment: PutItem with PK2/SK2 set
    - GetCommentByID: GetItem on base keys
    - GetCommentsByGamePost: Query GSI2 by PK2, order by SK2 (ScanIndexForward false for latest-first)
    - CountCommentsByGamePost: Query GSI2 Select=COUNT

- Feedback (reaction on GamePost)
  - Struct: { GamePostID, UserID, Type, Date }
  - PK = "GAMEPOST#" + <gamePostId>
  - SK = "FEEDBACK#" + <userId> + "#" + <type>
  - EntityType = "FEEDBACK"
  - GSI2:
    - PK2 = "FEEDBACK#GAMEPOST#" + <gamePostId>
    - SK2 = <Type> + "#" + <UserID>
  - Access patterns:
    - CreateFeedback: PutItem with PK2/SK2 set (idempotent on existence check)
    - GetFeedbackByUserAndGamePostAndType: GetItem
    - GetFeedbacksByGamePost: Query GSI2 by PK2 to retrieve all feedbacks
    - CountFeedbacksByGamePostAndType: Query GSI2 with begins_with(SK2, <Type> + "#") and Select=COUNT

Other User-centric Entities
- UserFavoriteTeam, UserFavoriteGame, and UserFollows follow the same single-table convention under PK=USER#<userId> with type-specific SK prefixes.
- All expose Is/Count/List operations using GetItem or EntityTypeIndex when needing type-wide sets.

Relationships and How They’re Represented
- League -> Seasons: colocated by PK=LEAGUE#<leagueId>, SK=LEAGUESEASON#<seasonId>. Querying by PK fetches all seasons of a league efficiently.
- LeagueSeason -> Games: games stored with PK=LEAGUE#<leagueId>, SK=GAME#<gameId>, plus attributes including LeagueSeasonID and Date. GetGamesByLeagueSeason narrows by LeagueID + season, leveraging item attributes for filtering and time bounds if provided; EntityTypeDateIndex supports global time-range search by type.
- Team -> TeamLeagueSeason: relationship/stats items colocated under team for quick aggregation and per-team season stats.
- User -> Favorites (teams/games) and follows: colocated under user’s PK with dedicated SK prefixes, allowing fast per-user queries.
- GamePost -> Comments/Feedback: colocated under GAMEPOST# PK for direct get/delete, and also indexed in GSI2 via PK2/SK2 for ordered listing and counting.
- User -> UserPlaces: colocated under user PK with SK=USERPLACE#. A user-scoped EntityType value ("USER_PLACE#<userId>") plus Date attribute enable ordering in EntityTypeDateIndex.

Optimized Search/Access Patterns (by entity)
- Leagues
  - List: EntityTypeIndex(EntityType=LEAGUE)
  - Sorted list/prefix search: EntityTypeNameIndex(EntityType=LEAGUE, begins_with(Name, prefix))
  - Get by ID: GetItem

- Teams
  - Get by ID: GetItem
  - List all: EntityTypeIndex(EntityType=TEAM)
  - By name prefix: if enabled, EntityTypeNameIndex(EntityType=TEAM, begins_with(Name, prefix))

- LeagueSeasons
  - For a league: Query table with PK=LEAGUE#<leagueId> and SK begins_with(LEAGUESEASON#)
  - Batch get by composite ids when needed

- Games
  - In a league season: Query table with PK=LEAGUE#<leagueId> + filters on LeagueSeasonID and optional team filters; paginate with LastEvaluatedKey
  - Global by time/status/team: EntityTypeDateIndex(EntityType=GAME, Date BETWEEN start/end) and FilterExpression for league/season/team/status constraints; supports ascending/descending via ScanIndexForward
  - Favorites of a user: query favorites under USER#<userId>, then fetch games by keys

- User Places
  - For a user: Query PK=USER#<userId> and begins_with(SK, USERPLACE#)
  - Ordered by last used: EntityTypeDateIndex(EntityType="USER_PLACE#<userId>", Date desc)

- Game Posts
  - For a user by time window: EntityTypeDateIndex(EntityType="GAMEPOST#<userId>", Date BETWEEN ...), order asc/desc
  - By user+game: GetItem(PK=USER#<userId>, SK=GAMEPOST#<gameId>)
  - Comments: GSI2(PK2="COMMENT#GAMEPOST#<postId>") ordered by SK2=Date; count via Select=COUNT
  - Feedbacks: GSI2(PK2="FEEDBACK#GAMEPOST#<postId>"); filter by type via begins_with(SK2, Type + "#"); counting via Select=COUNT

Pagination
- The code uses a consistent PaginationParams struct { Limit, NextToken }.
- For queries supporting pagination, the NextToken is the DynamoDB ExclusiveStartKey/LastEvaluatedKey map.
- Utilities util.GetOnePage and util.ConsumeQuery encapsulate one-page fetch and streaming consumption; order can be set via ScanIndexForward.

Naming/Case Considerations
- Name fields are compared using lowercase prefixes in ListLeagues. Ensure names stored for EntityTypeNameIndex are either lowercased at write time or use an additional normalized attribute for the index sort key.
- Date formatting: always use time.RFC3339 to ensure correct lexical ordering in GSIs.

Examples (key shapes)
- League: (PK="LEAGUE#L123", SK="LEAGUE#L123", EntityType="LEAGUE")
- LeagueSeason: (PK="LEAGUE#L123", SK="LEAGUESEASON#S2025", EntityType="LEAGUESEASON")
- Team: (PK="TEAM#T456", SK="TEAM#T456", EntityType="TEAM")
- Game: (PK="LEAGUE#L123", SK="GAME#G789", EntityType="GAME", LeagueSeasonID="L123#S2025", Date="2025-09-15T09:00:00Z")
- UserFavoriteTeam: (PK="USER#U1", SK="USERFAVTEAM#T456", EntityType="USERFAVTEAM")
- UserFavoriteGame: (PK="USER#U1", SK="USERFAVGAME#G789", EntityType="USERFAVGAME")
- UserFollows: (PK="USER#U1", SK="USERFOLLOWS#U2", EntityType="USERFOLLOWS", StartDate="2025-09-01T10:00:00Z")
- UserPlace: (PK="USER#U1", SK="USERPLACE#P321", EntityType="USER_PLACE#U1", Date="2025-09-14T20:00:00Z")
- GamePost: (PK="USER#U1", SK="GAMEPOST#G789", EntityType="GAMEPOST#U1", Date="2025-09-15T10:00:00Z")
- Comment: (PK="GAMEPOST#GP1", SK="COMMENT#<uuid>", EntityType="COMMENT", PK2="COMMENT#GAMEPOST#GP1", SK2="2025-09-15T10:05:00Z")
- Feedback: (PK="GAMEPOST#GP1", SK="FEEDBACK#U1#LIKE", EntityType="FEEDBACK", PK2="FEEDBACK#GAMEPOST#GP1", SK2="LIKE#U1")

Operational Notes
- Batch operations: BatchGet used for fetching multiple LeagueSeasons or aggregating favorites; keep batch size under DynamoDB limits (100)
- Idempotency: Some create operations (e.g., CreateFeedback) check for duplicates before writing.
- Authorization checks: Update/Delete for comments verifies ownership by user.

Extending the Model
- Add new entity prefixes and ensure they set EntityType appropriately.
- If ordering by another attribute is needed, consider adding a dedicated GSI with a normalized sort attribute.
- Maintain the pattern of colocating relationship items under the most common query PK (e.g., parent entity) to minimize cross-partition queries.

Index Summary (quick reference)
- EntityTypeIndex: PK=EntityType, SK=(projected); list by type.
- EntityTypeNameIndex: PK=EntityType, SK=Name; sorted/prefix search by name.
- EntityTypeDateIndex: PK=EntityType, SK=Date; time window queries.
- GSI2: PK=PK2, SK=SK2; custom fan-out patterns (comments/feedback).

This documentation reflects current patterns in persistence/database.go, persistence/places.go, and persistence/game_post*.go. If you add new entities or access patterns, update this README to keep it aligned with the codebase.