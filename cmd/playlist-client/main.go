package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	playlistv1 "github.com/Alamezon/playlist-service/gen/playlist/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

func main() {
	if len(os.Args) < 2 {
		printUsageAndExit()
	}
	cmd := os.Args[1]

	// Global flags (после команды, до `--`)
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	addr := fs.String("addr", "localhost:8080", "gRPC server address")
	token := fs.String("token", "", "auth token (sent as metadata 'authorization')")
	userID := fs.String("user-id", "", "user id (sent as metadata 'x-user-id' - dev fallback)")
	timeout := fs.Duration("timeout", 3*time.Second, "request timeout")

	// Разделяем глобальные и командные флаги по `--`
	args := os.Args[2:]
	split := len(args)
	for i, a := range args {
		if a == "--" {
			split = i
			break
		}
	}
	globalArgs := args[:split]
	cmdArgs := []string{}
	if split < len(args) {
		cmdArgs = args[split+1:]
	}

	_ = fs.Parse(globalArgs)

	// Dial
	dialCtx, cancelDial := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDial()

	conn, err := grpc.DialContext(dialCtx, *addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial %s: %v", *addr, err)
	}
	defer conn.Close()

	// Request ctx
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	// Metadata
	if *token != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", *token)
	}
	if *userID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-user-id", *userID)
	}

	switch cmd {
	case "health":
		runHealth(ctx, conn)
	case "create":
		runCreate(ctx, conn, cmdArgs)
	case "get":
		runGet(ctx, conn, cmdArgs)
	case "update":
		runUpdate(ctx, conn, cmdArgs)
	case "delete":
		runDelete(ctx, conn, cmdArgs)
	case "add-track":
		runAddTrack(ctx, conn, cmdArgs)
	case "remove-track":
		runRemoveTrack(ctx, conn, cmdArgs)
	case "search":
		runSearch(ctx, conn, cmdArgs)
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		printUsageAndExit()
	}
}

func runHealth(ctx context.Context, conn *grpc.ClientConn) {
	c := healthpb.NewHealthClient(conn)
	resp, err := c.Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		log.Fatalf("health check failed: %v", err)
	}
	fmt.Printf("status: %s\n", resp.Status.String())
}

func runCreate(ctx context.Context, conn *grpc.ClientConn, args []string) {
	createFS := flag.NewFlagSet("create", flag.ExitOnError)
	title := createFS.String("title", "My Playlist", "playlist title")
	description := createFS.String("description", "demo playlist", "playlist description")
	isPublic := createFS.Bool("public", false, "is public")
	_ = createFS.Parse(args)

	c := playlistv1.NewPlaylistServiceClient(conn)
	resp, err := c.CreatePlaylist(ctx, &playlistv1.CreatePlaylistRequest{
		Title:       *title,
		Description: *description,
		IsPublic:    *isPublic,
	})
	if err != nil {
		log.Printf("CreatePlaylist error: %v", err)
		return
	}

	fmt.Printf("playlist created: id=%s title=%s owner=%s\n", resp.Id, resp.Title, resp.OwnerUserId)
}

func runGet(ctx context.Context, conn *grpc.ClientConn, args []string) {
	getFS := flag.NewFlagSet("get", flag.ExitOnError)
	id := getFS.String("id", "", "playlist id")
	includeTracks := getFS.Bool("include-tracks", false, "include tracks in response")
	_ = getFS.Parse(args)

	if *id == "" {
		log.Printf("missing -id")
		return
	}

	c := playlistv1.NewPlaylistServiceClient(conn)
	resp, err := c.GetPlaylist(ctx, &playlistv1.GetPlaylistRequest{
		PlaylistId:    *id,
		IncludeTracks: *includeTracks,
	})
	if err != nil {
		log.Printf("GetPlaylist error: %v", err)
		return
	}

	fmt.Printf("playlist: id=%s title=%s owner=%s public=%v likes=%d\n",
		resp.Id, resp.Title, resp.OwnerUserId, resp.IsPublic, resp.LikeCount)

	if *includeTracks {
		fmt.Printf("tracks (%d):\n", len(resp.Tracks))
		for _, t := range resp.Tracks {
			added := ""
			if t.AddedAt != nil {
				added = t.AddedAt.AsTime().Format(time.RFC3339)
			}
			fmt.Printf("  - track_id=%s position=%d added_at=%s\n", t.TrackId, t.Position, added)
		}
	}
}

func runUpdate(ctx context.Context, conn *grpc.ClientConn, args []string) {
	updFS := flag.NewFlagSet("update", flag.ExitOnError)
	id := updFS.String("id", "", "playlist id")
	title := updFS.String("title", "", "new title (optional)")
	description := updFS.String("description", "", "new description (optional)")
	isPublic := updFS.Bool("public", false, "set public=true/false (optional, use with -set-public)")
	setPublic := updFS.Bool("set-public", false, "whether to apply -public flag")
	_ = updFS.Parse(args)

	if *id == "" {
		log.Printf("missing -id")
		return
	}

	req := &playlistv1.UpdatePlaylistRequest{PlaylistId: *id}
	if *title != "" {
		req.TitleUpdate = &playlistv1.UpdatePlaylistRequest_Title{Title: *title}
	}
	if *description != "" {
		req.DescriptionUpdate = &playlistv1.UpdatePlaylistRequest_Description{Description: *description}
	}
	if *setPublic {
		req.PublicUpdate = &playlistv1.UpdatePlaylistRequest_IsPublic{IsPublic: *isPublic}
	}

	c := playlistv1.NewPlaylistServiceClient(conn)
	resp, err := c.UpdatePlaylist(ctx, req)
	if err != nil {
		log.Printf("UpdatePlaylist error: %v", err)
		return
	}

	fmt.Printf("updated: id=%s title=%s public=%v description=%s\n",
		resp.Id, resp.Title, resp.IsPublic, resp.Description)
}

func runDelete(ctx context.Context, conn *grpc.ClientConn, args []string) {
	delFS := flag.NewFlagSet("delete", flag.ExitOnError)
	id := delFS.String("id", "", "playlist id")
	_ = delFS.Parse(args)

	if *id == "" {
		log.Printf("missing -id")
		return
	}

	c := playlistv1.NewPlaylistServiceClient(conn)
	_, err := c.DeletePlaylist(ctx, &playlistv1.DeletePlaylistRequest{PlaylistId: *id})
	if err != nil {
		log.Printf("DeletePlaylist error: %v", err)
		return
	}

	fmt.Println("deleted")
}

func runAddTrack(ctx context.Context, conn *grpc.ClientConn, args []string) {
	fs := flag.NewFlagSet("add-track", flag.ExitOnError)

	// основные флаги
	pid := fs.String("playlist-id", "", "playlist id")
	tid := fs.String("track-id", "", "track id")

	// алиасы
	pidAlias := fs.String("pid", "", "playlist id (alias)")
	tidAlias := fs.String("tid", "", "track id (alias)")

	// position: uint32 в proto, 0 = append (сервер конвертирует 0 -> -1 для repo)
	position := fs.Uint("position", 0, "position (default 0 = append)")
	_ = fs.Parse(args)

	playlistID := *pid
	if playlistID == "" {
		playlistID = *pidAlias
	}
	trackID := *tid
	if trackID == "" {
		trackID = *tidAlias
	}

	if playlistID == "" || trackID == "" {
		log.Printf("missing -playlist-id/-pid or -track-id/-tid")
		return
	}

	c := playlistv1.NewPlaylistServiceClient(conn)
	_, err := c.AddTrack(ctx, &playlistv1.AddTrackRequest{
		PlaylistId: playlistID,
		TrackId:    trackID,
		Position:   uint32(*position),
	})
	if err != nil {
		log.Printf("AddTrack error: %v", err)
		return
	}

	fmt.Println("track added")
}

func runRemoveTrack(ctx context.Context, conn *grpc.ClientConn, args []string) {
	fs := flag.NewFlagSet("remove-track", flag.ExitOnError)

	pid := fs.String("playlist-id", "", "playlist id")
	tid := fs.String("track-id", "", "track id")
	pidAlias := fs.String("pid", "", "playlist id (alias)")
	tidAlias := fs.String("tid", "", "track id (alias)")
	_ = fs.Parse(args)

	playlistID := *pid
	if playlistID == "" {
		playlistID = *pidAlias
	}
	trackID := *tid
	if trackID == "" {
		trackID = *tidAlias
	}

	if playlistID == "" || trackID == "" {
		log.Printf("missing -playlist-id/-pid or -track-id/-tid")
		return
	}

	c := playlistv1.NewPlaylistServiceClient(conn)
	_, err := c.RemoveTrack(ctx, &playlistv1.RemoveTrackRequest{
		PlaylistId: playlistID,
		TrackId:    trackID,
	})
	if err != nil {
		log.Printf("RemoveTrack error: %v", err)
		return
	}

	fmt.Println("track removed")
}

func runSearch(ctx context.Context, conn *grpc.ClientConn, args []string) {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	q := fs.String("q", "", "query text")
	onlyPublic := fs.Bool("only-public", false, "search only public playlists")
	owner := fs.String("owner", "", "owner_user_id filter (allowed only for self)")
	limit := fs.Uint("limit", 20, "limit (max 100)")
	offset := fs.Uint("offset", 0, "offset")
	_ = fs.Parse(args)

	c := playlistv1.NewPlaylistServiceClient(conn)
	resp, err := c.SearchPlaylists(ctx, &playlistv1.SearchPlaylistsRequest{
		Query:       *q,
		OnlyPublic:  *onlyPublic,
		Limit:       uint32(*limit),
		Offset:      uint32(*offset),
		OwnerUserId: *owner,
	})
	if err != nil {
		log.Printf("SearchPlaylists error: %v", err)
		return
	}

	fmt.Printf("playlists=%d next_offset=%d\n", len(resp.Playlists), resp.NextOffset)
	for i, p := range resp.Playlists {
		fmt.Printf("%d) id=%s title=%q owner=%s public=%v likes=%d\n",
			i+1, p.Id, p.Title, p.OwnerUserId, p.IsPublic, p.LikeCount)
	}
}

func printUsageAndExit() {
	fmt.Println(`Usage:
  playlist-client <command> [global flags] -- [command flags]

Commands:
  health
  create
  get
  update
  delete
  add-track
  remove-track
  search

Global flags:
  -addr     string     gRPC server address (default "localhost:8080")
  -token    string     auth token, sent as metadata 'authorization'
  -user-id  string     dev fallback user id, sent as metadata 'x-user-id'
  -timeout  duration   request timeout (default 3s)

Examples:
  go run .\cmd\playlist-client health -addr localhost:8080

  go run .\cmd\playlist-client create -addr localhost:8080 -token user-1 -- -title "Chill" -description "Lo-fi" -public
  go run .\cmd\playlist-client get    -addr localhost:8080 -token user-1 -- -id <PLAYLIST_ID> -include-tracks

  go run .\cmd\playlist-client add-track    -addr localhost:8080 -token user-1 -- -pid <ID> -tid t1
  go run .\cmd\playlist-client remove-track -addr localhost:8080 -token user-1 -- -pid <ID> -tid t1
  go run .\cmd\playlist-client search -addr localhost:8080 -token user-1 -- -q "chill" -limit 20`)
  os.Exit(1)
}
