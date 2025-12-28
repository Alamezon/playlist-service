package search

import (
	"context"
    "strings"
	"time"

	searchv1 "github.com/Alamezon/playlist-service/gen/search/v1"
	"github.com/Alamezon/playlist-service/internal/clients/grpcutil"
	"google.golang.org/grpc"
    "google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type GRPCClient struct {
	conn    *grpc.ClientConn
	client  searchv1.SearchServiceClient // <-- возможно нужно переименовать
	timeout time.Duration
}

func NewGRPCClient(ctx context.Context, addr string, timeout time.Duration) (*GRPCClient, error) {
	conn, err := grpcutil.DialInsecure(ctx, addr)
	if err != nil {
		return nil, err
	}

	return &GRPCClient{
		conn:    conn,
		client:  searchv1.NewSearchServiceClient(conn), // <-- возможно нужно переименовать
		timeout: timeout,
	}, nil
}

func (c *GRPCClient) Close() error {
	return c.conn.Close()
}

func (c *GRPCClient) Execute(ctx context.Context, req *searchv1.SearchRequest) (*searchv1.SearchResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	return c.client.Execute(callCtx, req)
}

func (c *GRPCClient) TrackExists(ctx context.Context, trackID string) (bool, error) {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return false, nil
	}

	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &searchv1.SearchRequest{}
	fillTrackExistsRequest(req, trackID)

	resp, err := c.client.Execute(callCtx, req)
	if err != nil {
		return false, err
	}
	return searchResponseHasAnyResults(resp), nil
}

// fillTrackExistsRequest пытается заполнить SearchRequest максимально совместимо с любым proto:
// - если есть поле filters (Struct/map) — кладёт туда {entity:"track", track_id:"..."}
// - иначе пробует прямые поля entity/track_id/id
// - выставляет limit/page_size=1, offset/page=0
// - если ничего не нашли — кладёт query=trackID (fallback)
func fillTrackExistsRequest(req *searchv1.SearchRequest, trackID string) {
	m := req.ProtoReflect()

	// 1) limit/page_size = 1
	setUIntByNames(m, 1, "limit", "page_size", "pagesize", "size")
	// 2) offset/page = 0
	setUIntByNames(m, 0, "offset", "page", "from")

	// 3) Пытаемся заполнить filters (Struct or map)
	filtersSet := setFiltersIfPossible(m, map[string]any{
		"entity":   "track",
		"track_id": trackID,
		"id":       trackID, // на случай если сервис ожидает id
	})

	// 4) Если filters нет — пробуем прямые поля
	directSet := false
	directSet = setStringByNames(m, "track_id", trackID) || directSet
	directSet = setStringByNames(m, "id", trackID) || directSet
	_ = setStringByNames(m, "entity", "track") // не обязательно, но полезно
	// иногда поле может называться type/kind
	_ = setStringByNames(m, "type", "track")
	_ = setStringByNames(m, "kind", "track")

	// 5) query fallback
	if !(filtersSet || directSet) {
		_ = setStringByNames(m, "query", trackID)
	} else {
		// если есть query — оставим пустым, чтобы не мешало
		_ = setStringByNames(m, "query", "")
	}
}

func setUIntByNames(m protoreflect.Message, v uint64, names ...string) bool {
	for _, n := range names {
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(n))
		if fd == nil {
			continue
		}
		switch fd.Kind() {
		case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
			m.Set(fd, protoreflect.ValueOfUint32(uint32(v)))
			return true
		case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
			m.Set(fd, protoreflect.ValueOfUint64(v))
			return true
		case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
			m.Set(fd, protoreflect.ValueOfInt32(int32(v)))
			return true
		case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
			m.Set(fd, protoreflect.ValueOfInt64(int64(v)))
			return true
		}
	}
	return false
}

func setStringByNames(m protoreflect.Message, name string, value string) bool {
	fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
	if fd == nil || fd.Kind() != protoreflect.StringKind {
		return false
	}
	m.Set(fd, protoreflect.ValueOfString(value))
	return true
}

// setFiltersIfPossible пытается установить фильтры, если в SearchRequest есть:
// - поле filters типа google.protobuf.Struct
// - либо map<string, ...> (в proto это будет Kind=Message? на самом деле map=MapKind)
// Возвращает true, если что-то удалось установить.
func setFiltersIfPossible(m protoreflect.Message, kv map[string]any) bool {
	// Частые имена: filters / filter / params
	for _, name := range []string{"filters", "filter", "params"} {
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
		if fd == nil {
			continue
		}

		// map поле
		if fd.IsMap() {
			mv := m.Mutable(fd).Map()
			// map values могут быть string/int/bool или message — выставим string только где можно
			for k, raw := range kv {
				vStr, ok := raw.(string)
				if !ok {
					continue
				}
				// ключ всегда string
				mapKey := protoreflect.ValueOfString(k).MapKey()

				// пытаемся положить string
				switch fd.MapValue().Kind() {
				case protoreflect.StringKind:
					mv.Set(mapKey, protoreflect.ValueOfString(vStr))
				}
			}
			return true
		}

		// Struct поле
		if fd.Kind() == protoreflect.MessageKind {
			msgName := string(fd.Message().FullName())
			if msgName == "google.protobuf.Struct" {
				st, err := structpb.NewStruct(kv)
				if err != nil {
					return false
				}
				m.Set(fd, protoreflect.ValueOfMessage(st.ProtoReflect()))
				return true
			}
		}
	}

	return false
}


func searchResponseHasAnyResults(resp *searchv1.SearchResponse) bool {
	if resp == nil {
		return false
	}

	m := resp.ProtoReflect()
	fields := m.Descriptor().Fields()

	// Сначала пробуем “типичные” названия полей с результатами.
	preferred := map[string]struct{}{
		"items":     {},
		"results":   {},
		"hits":      {},
		"entities":  {},
		"tracks":    {},
		"documents": {},
	}

	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Cardinality() != protoreflect.Repeated {
			continue
		}
		name := string(fd.Name()) // имя в proto (snake_case)
		if _, ok := preferred[name]; ok {
			return m.Get(fd).List().Len() > 0
		}
	}

	// Фоллбек: любое repeated поле (если схема нестандартная)
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Cardinality() != protoreflect.Repeated {
			continue
		}
		if m.Get(fd).List().Len() > 0 {
			return true
		}
	}

	return false
}
