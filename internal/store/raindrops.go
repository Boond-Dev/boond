package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/domain"
	"github.com/driftywinds/boond/internal/platform"
	"github.com/jackc/pgx/v5"
)

const raindropColumns = `r.id, r.owner_id, r.creator_id, r.collection_id,
	coalesce(r.trashed_from_collection_id,0), r.title, r.excerpt, r.note, r.link,
	r.canonical_url, r.duplicate_key, r.domain, r.type, r.cover, r.media,
	r.important, r.broken, r.removed, r.duplicate_of, r.cache_status, r.cache_size,
	r.cache_created_at, r.file_json, r.order_index, r.reminder_at, r.created_at,
	r.updated_at, coalesce(cu.full_name,''), r.deleted_at`

func (s *Store) ListRaindrops(ctx context.Context, userID, collectionID int64, search, sort string, page, perpage int, nested bool) ([]*domain.Raindrop, int, error) {
	if perpage <= 0 {
		perpage = 25
	}
	if perpage > 50 {
		perpage = 50
	}
	if page < 0 {
		page = 0
	}
	ids, err := s.AccessibleCollectionIDs(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	where := []string{"r.deleted_at IS NULL"}
	args := []any{}
	add := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	switch collectionID {
	case 0:
		userArg := add(userID)
		if len(ids) == 0 {
			where = append(where, "r.collection_id = -1", "r.owner_id = "+userArg)
		} else {
			where = append(where, "(r.collection_id = ANY("+add(ids)+") OR (r.collection_id = -1 AND r.owner_id = "+userArg+"))")
		}
	case -1:
		where = append(where, "r.collection_id = -1", "r.owner_id = "+add(userID))
	case -99:
		where = append(where, "r.collection_id = -99", "r.owner_id = "+add(userID))
	default:
		if !containsID(ids, collectionID) {
			return nil, 0, domain.NotFound("collection not found")
		}
		scope := []int64{collectionID}
		if nested {
			scope = s.descendantIDs(ctx, collectionID)
		}
		where = append(where, "r.collection_id = ANY("+add(scope)+")")
	}
	if search != "" {
		clause, searchArgs, err := buildSearch(search)
		if err != nil {
			return nil, 0, err
		}
		where = append(where, clause)
		args = append(args, searchArgs...)
	}
	// The search builder uses ? placeholders; convert them to $N after all args are known.
	whereSQL := strings.Join(where, " AND ")
	whereSQL, args = numberPlaceholders(whereSQL, args)

	countSQL := `SELECT count(*) FROM raindrops r JOIN users cu ON cu.id=r.creator_id WHERE ` + whereSQL
	var total int
	if err := s.DB.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := orderClause(sort)
	limit := addArg(&args, perpage)
	offset := addArg(&args, page*perpage)
	sql := `SELECT ` + raindropColumns + ` FROM raindrops r JOIN users cu ON cu.id=r.creator_id
		WHERE ` + whereSQL + ` ORDER BY ` + order + ` LIMIT ` + limit + ` OFFSET ` + offset
	rows, err := s.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []*domain.Raindrop
	for rows.Next() {
		r, err := scanRaindrop(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for _, r := range items {
		if err := s.loadRaindropTags(ctx, r); err != nil {
			return nil, 0, err
		}
		if err := s.loadRaindropHighlights(ctx, r); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (s *Store) GetRaindrop(ctx context.Context, userID, id int64) (*domain.Raindrop, error) {
	row := s.DB.QueryRow(ctx, `SELECT `+raindropColumns+` FROM raindrops r
		JOIN users cu ON cu.id=r.creator_id WHERE r.id=$1 AND r.deleted_at IS NULL`, id)
	r, err := scanRaindrop(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NotFound("raindrop not found")
	}
	if err != nil {
		return nil, err
	}
	if !s.canReadRaindrop(ctx, userID, r) {
		return nil, domain.NotFound("raindrop not found")
	}
	if err := s.loadRaindropTags(ctx, r); err != nil {
		return nil, err
	}
	if err := s.loadRaindropHighlights(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Store) CreateRaindrop(ctx context.Context, userID int64, in domain.RaindropInput) (*domain.Raindrop, error) {
	if in.Link == nil || strings.TrimSpace(*in.Link) == "" {
		return nil, domain.Validation("link", "link is required")
	}
	norm, err := platform.NormalizeURL(*in.Link)
	if err != nil {
		return nil, domain.Validation("link", err.Error())
	}
	collectionID := int64(-1)
	if in.CollectionID != nil {
		collectionID = *in.CollectionID
	}
	if collectionID == -99 {
		return nil, domain.Validation("collectionId", "cannot create directly in Trash")
	}
	ownerID, err := s.resolveWriteOwner(ctx, userID, collectionID)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(ptrString(in.Title))
	if title == "" {
		title = norm.Link
	}
	typ := ptrString(in.Type)
	if typ == "" {
		typ = "link"
	}
	if !validRaindropType(typ) {
		return nil, domain.Validation("type", "invalid type")
	}
	media := []domain.Media{}
	if in.Media != nil {
		media = *in.Media
	}
	mediaJSON, _ := json.Marshal(media)
	cover := ptrString(in.Cover)
	order := 0.0
	if in.Order != nil {
		order = *in.Order
	} else {
		_ = s.DB.QueryRow(ctx, `SELECT coalesce(max(order_index),0)+1 FROM raindrops
			WHERE collection_id=$1 AND deleted_at IS NULL`, collectionID).Scan(&order)
	}
	var initialTags []string
	if in.Tags != nil {
		initialTags = *in.Tags
	}
	if err := validateRaindropValues(title, ptrString(in.Excerpt), ptrString(in.Note), initialTags); err != nil {
		return nil, err
	}
	created := time.Now().UTC()
	if in.Created != nil && !in.Created.IsZero() {
		created = in.Created.UTC()
	}
	var id int64
	err = s.InTx(ctx, func(tx pgx.Tx) error {
		if in.Order != nil {
			if _, err := tx.Exec(ctx, `UPDATE raindrops SET order_index=order_index+1
				WHERE collection_id=$1 AND order_index >= $2 AND deleted_at IS NULL`, collectionID, order); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO raindrops
			(owner_id, creator_id, collection_id, title, excerpt, note, link, canonical_url,
			 duplicate_key, domain, type, cover, media, important, removed, order_index,
			 reminder_at, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::jsonb,$14,$15,$16,$17,$18,$18)
			RETURNING id`,
			ownerID, userID, collectionID, title, ptrString(in.Excerpt), ptrString(in.Note),
			norm.Link, norm.Link, norm.DuplicateKey, norm.Domain, typ, nullString(cover),
			string(mediaJSON), ptrBool(in.Important), collectionID == -99, order,
			reminderTime(in.Reminder), created).Scan(&id); err != nil {
			return err
		}
		if in.Tags != nil {
			if err := s.setTagsTx(ctx, tx, ownerID, id, *in.Tags); err != nil {
				return err
			}
		}
		if len(in.Highlights) > 0 {
			if err := s.setHighlightsTx(ctx, tx, userID, id, in.Highlights); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE collections SET count=(SELECT count(*) FROM raindrops
			WHERE collection_id=$1 AND deleted_at IS NULL), updated_at=now(),
			version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, collectionID); err != nil && collectionID > 0 {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE users SET last_action=nextval('last_action_seq'), updated_at=now() WHERE id=$1`, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	_ = s.RefreshStats(ctx, userID)
	if ownerID != userID {
		_ = s.RefreshStats(ctx, ownerID)
	}
	return s.GetRaindrop(ctx, userID, id)
}

func (s *Store) UpdateRaindrop(ctx context.Context, userID, id int64, in domain.RaindropInput) (*domain.Raindrop, error) {
	current, err := s.GetRaindrop(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if !s.canWriteRaindrop(ctx, userID, current) {
		return nil, domain.Forbidden("no write access")
	}
	oldCollection := current.CollectionID
	if in.CollectionID != nil && *in.CollectionID != current.CollectionID {
		owner, err := s.resolveWriteOwner(ctx, userID, *in.CollectionID)
		if err != nil {
			return nil, err
		}
		current.User = domain.Ref{ID: owner}
		current.CollectionID = *in.CollectionID
		current.Collection = domain.Ref{ID: *in.CollectionID}
	}
	if in.Link != nil {
		norm, err := platform.NormalizeURL(*in.Link)
		if err != nil {
			return nil, domain.Validation("link", err.Error())
		}
		current.Link = norm.Link
		current.Domain = norm.Domain
		current.Duplicate = nil
	}
	if in.Title != nil {
		current.Title = *in.Title
	}
	if in.Excerpt != nil {
		current.Excerpt = *in.Excerpt
	}
	if in.Note != nil {
		current.Note = *in.Note
	}
	if in.Type != nil {
		if !validRaindropType(*in.Type) {
			return nil, domain.Validation("type", "invalid type")
		}
		current.Type = *in.Type
	}
	if in.Cover != nil {
		current.Cover = *in.Cover
	}
	if in.Media != nil {
		current.Media = *in.Media
	}
	if in.Important != nil {
		current.Important = *in.Important
	}
	if in.Order != nil {
		current.Order = *in.Order
	}
	if in.Reminder != nil {
		current.Reminder = in.Reminder
	}
	trashedFrom := current.TrashedFrom
	if in.Removed != nil && *in.Removed {
		if current.CollectionID > 0 {
			trashedFrom = current.CollectionID
		}
		current.Removed = true
		current.CollectionID = -99
		current.Collection = domain.Ref{ID: -99}
	}
	if in.Removed != nil && !*in.Removed && current.CollectionID == -99 {
		current.Removed = false
		if trashedFrom > 0 {
			var exists bool
			_ = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM collections WHERE id=$1)`, trashedFrom).Scan(&exists)
			if exists {
				current.CollectionID = trashedFrom
			} else {
				current.CollectionID = -1
			}
		} else {
			current.CollectionID = -1
		}
		trashedFrom = 0
		current.Collection = domain.Ref{ID: current.CollectionID}
	}
	if in.CollectionID != nil {
		if *in.CollectionID == -99 {
			if oldCollection > 0 {
				trashedFrom = oldCollection
			}
		} else if *in.CollectionID > 0 {
			trashedFrom = 0
		}
		current.Removed = current.CollectionID == -99
	}
	current.Removed = current.CollectionID == -99
	effectiveTags := current.Tags
	if in.Tags != nil {
		effectiveTags = *in.Tags
	}
	if err := validateRaindropValues(current.Title, current.Excerpt, current.Note, effectiveTags); err != nil {
		return nil, err
	}
	norm, _ := platform.NormalizeURL(current.Link)
	mediaJSON, _ := json.Marshal(current.Media)
	reminder := reminderTime(current.Reminder)
	duplicateClause := ""
	if in.Link != nil {
		duplicateClause = ", duplicate_of=NULL"
	}
	err = s.InTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE raindrops SET collection_id=$2, owner_id=$3, title=$4,
			excerpt=$5, note=$6, link=$7, canonical_url=$8, duplicate_key=$9, domain=$10,
			type=$11, cover=$12, media=$13::jsonb, important=$14, removed=$15,
			order_index=$16, reminder_at=$17, trashed_from_collection_id=$18, updated_at=now()`+duplicateClause+`
			WHERE id=$1 AND deleted_at IS NULL`,
			id, current.CollectionID, current.User.ID, current.Title, current.Excerpt,
			current.Note, norm.Link, norm.Link, norm.DuplicateKey, norm.Domain, current.Type,
			nullString(current.Cover), string(mediaJSON), current.Important, current.CollectionID == -99,
			current.Order, reminder, nullInt64(trashedFrom))
		if err != nil {
			return err
		}
		if in.Tags != nil {
			if err := s.setTagsTx(ctx, tx, current.User.ID, id, *in.Tags); err != nil {
				return err
			}
		}
		if len(in.Highlights) > 0 {
			if err := s.setHighlightsTx(ctx, tx, userID, id, in.Highlights); err != nil {
				return err
			}
		}
		if oldCollection != current.CollectionID {
			if oldCollection > 0 {
				if _, err := tx.Exec(ctx, `UPDATE collections SET count=(SELECT count(*) FROM raindrops
					WHERE collection_id=$1 AND deleted_at IS NULL), updated_at=now(),
					version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, oldCollection); err != nil {
					return err
				}
			}
			if current.CollectionID > 0 {
				if _, err := tx.Exec(ctx, `UPDATE collections SET count=(SELECT count(*) FROM raindrops
					WHERE collection_id=$1 AND deleted_at IS NULL), updated_at=now(),
					version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, current.CollectionID); err != nil {
					return err
				}
			}
		}
		_, err = tx.Exec(ctx, `UPDATE users SET last_action=nextval('last_action_seq'), updated_at=now() WHERE id=$1`, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	_ = s.RefreshStats(ctx, userID)
	if current.User.ID != userID {
		_ = s.RefreshStats(ctx, current.User.ID)
	}
	return s.GetRaindrop(ctx, userID, id)
}

func (s *Store) DeleteRaindrop(ctx context.Context, userID, id int64) error {
	current, err := s.GetRaindrop(ctx, userID, id)
	if err != nil {
		return err
	}
	if !s.canWriteRaindrop(ctx, userID, current) {
		return domain.Forbidden("no write access")
	}
	err = s.InTx(ctx, func(tx pgx.Tx) error {
		if current.CollectionID == -99 {
			if _, err := tx.Exec(ctx, `DELETE FROM raindrops WHERE id=$1`, id); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `UPDATE raindrops SET trashed_from_collection_id=collection_id,
				collection_id=-99, removed=TRUE, updated_at=now() WHERE id=$1`, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE collections SET count=(SELECT count(*) FROM raindrops
			WHERE collection_id=$1 AND deleted_at IS NULL), updated_at=now(),
			version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, current.CollectionID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE tags SET count=(SELECT count(*) FROM raindrop_tags rt
			JOIN raindrops r ON r.id=rt.raindrop_id
			WHERE rt.tag_id=tags.id AND r.deleted_at IS NULL AND r.collection_id <> -99)
			WHERE owner_id=$1`, current.User.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE users SET last_action=nextval('last_action_seq'), updated_at=now() WHERE id=$1`, userID)
		return err
	})
	if err != nil {
		return err
	}
	return s.RefreshStats(ctx, current.User.ID)
}

func (s *Store) BatchUpdateRaindrops(ctx context.Context, userID, collectionID int64, ids []int64, dangerAll bool, search string, in domain.RaindropInput) (int, error) {
	if len(ids) == 0 && !dangerAll {
		return 0, domain.Validation("ids", "nothing selected")
	}
	if len(ids) == 0 {
		all, err := s.allScopeIDs(ctx, userID, collectionID, search)
		if err != nil {
			return 0, err
		}
		ids = all
	}
	count := 0
	for _, id := range ids {
		cur, err := s.GetRaindrop(ctx, userID, id)
		if err != nil {
			continue
		}
		next := in
		if in.Tags != nil {
			tags := append([]string{}, cur.Tags...)
			for _, t := range *in.Tags {
				if !containsString(tags, t) {
					tags = append(tags, t)
				}
			}
			next.Tags = &tags
		}
		if in.Media != nil {
			media := append([]domain.Media{}, cur.Media...)
			media = append(media, (*in.Media)...)
			next.Media = &media
		}
		if _, err := s.UpdateRaindrop(ctx, userID, id, next); err == nil {
			count++
		}
	}
	return count, nil
}

func (s *Store) allScopeIDs(ctx context.Context, userID, collectionID int64, search string) ([]int64, error) {
	var ids []int64
	for page := 0; ; page++ {
		list, total, err := s.ListRaindrops(ctx, userID, collectionID, search, "sort", page, 50, false)
		if err != nil {
			return nil, err
		}
		for _, r := range list {
			ids = append(ids, r.ID)
		}
		if len(ids) >= total || len(list) == 0 {
			break
		}
	}
	return ids, nil
}

func (s *Store) BatchDeleteRaindrops(ctx context.Context, userID, collectionID int64, ids []int64, dangerAll bool, search string) (int, error) {
	if len(ids) == 0 && !dangerAll {
		return 0, domain.Validation("ids", "nothing selected")
	}
	if len(ids) == 0 {
		all, err := s.allScopeIDs(ctx, userID, collectionID, search)
		if err != nil {
			return 0, err
		}
		ids = all
	}
	count := 0
	for _, id := range ids {
		if err := s.DeleteRaindrop(ctx, userID, id); err == nil {
			count++
		}
	}
	return count, nil
}

func (s *Store) loadRaindropTags(ctx context.Context, r *domain.Raindrop) error {
	rows, err := s.DB.Query(ctx, `SELECT t.display_name FROM raindrop_tags rt
		JOIN tags t ON t.id=rt.tag_id WHERE rt.raindrop_id=$1 ORDER BY lower(t.display_name)`, r.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	r.Tags = []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		r.Tags = append(r.Tags, name)
	}
	return rows.Err()
}

func (s *Store) loadRaindropHighlights(ctx context.Context, r *domain.Raindrop) error {
	rows, err := s.DB.Query(ctx, `SELECT id, text, note, color, position, created_at, updated_at
		FROM highlights WHERE raindrop_id=$1 ORDER BY created_at`, r.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	r.Highlights = []domain.Highlight{}
	for rows.Next() {
		var h domain.Highlight
		var pos []byte
		if err := rows.Scan(&h.ID, &h.Text, &h.Note, &h.Color, &pos, &h.Created, &h.LastUpdate); err != nil {
			return err
		}
		if len(pos) > 0 {
			h.Position = pos
		}
		r.Highlights = append(r.Highlights, h)
	}
	return rows.Err()
}

func (s *Store) setTagsTx(ctx context.Context, tx pgx.Tx, ownerID, raindropID int64, tags []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM raindrop_tags WHERE raindrop_id=$1`, raindropID); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, raw := range tags {
		name := strings.TrimSpace(raw)
		if name == "" || len(name) > 100 || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		var tagID int64
		if err := tx.QueryRow(ctx, `INSERT INTO tags (owner_id, name, display_name, count, last_used_at)
			VALUES ($1,$2,$3,0,now())
			ON CONFLICT (owner_id, name) DO UPDATE SET last_used_at=now()
			RETURNING id`, ownerID, name, name).Scan(&tagID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO raindrop_tags (raindrop_id, tag_id) VALUES ($1,$2)
			ON CONFLICT DO NOTHING`, raindropID, tagID); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `UPDATE tags SET count=(SELECT count(*) FROM raindrop_tags rt
		JOIN raindrops r ON r.id=rt.raindrop_id
		WHERE rt.tag_id=tags.id AND r.deleted_at IS NULL AND r.collection_id <> -99)
		WHERE owner_id=$1`, ownerID)
	return err
}

func (s *Store) setHighlightsTx(ctx context.Context, tx pgx.Tx, userID, raindropID int64, inputs []domain.HighlightInput) error {
	for _, in := range inputs {
		if in.ID == "" {
			if in.Text == nil || strings.TrimSpace(*in.Text) == "" {
				continue
			}
			id := platform.RandomHex(12)
			_, err := tx.Exec(ctx, `INSERT INTO highlights (id, raindrop_id, user_id, text, note, color, position)
				VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`, id, raindropID, userID, *in.Text,
				ptrString(in.Note), colorOr(in.Color), jsonOrNull(in.Position))
			if err != nil {
				return err
			}
			continue
		}
		if in.Text != nil && strings.TrimSpace(*in.Text) == "" {
			if _, err := tx.Exec(ctx, `DELETE FROM highlights WHERE id=$1 AND raindrop_id=$2`, in.ID, raindropID); err != nil {
				return err
			}
			continue
		}
		_, err := tx.Exec(ctx, `UPDATE highlights SET text=coalesce($3,text), note=coalesce($4,note),
			color=coalesce($5,color), position=coalesce($6::jsonb,position), updated_at=now()
			WHERE id=$1 AND raindrop_id=$2`, in.ID, raindropID, in.Text, in.Note, in.Color, jsonOrNull(in.Position))
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) resolveWriteOwner(ctx context.Context, userID, collectionID int64) (int64, error) {
	if collectionID == -1 {
		return userID, nil
	}
	if collectionID <= 0 {
		return 0, domain.Validation("collectionId", "invalid collection")
	}
	c, err := s.GetCollection(ctx, userID, collectionID)
	if err != nil {
		return 0, err
	}
	if c.Access.Level < 3 {
		return 0, domain.Forbidden("no write access to collection")
	}
	return c.User.ID, nil
}

func (s *Store) canReadRaindrop(ctx context.Context, userID int64, r *domain.Raindrop) bool {
	if r.User.ID == userID {
		return true
	}
	if r.CollectionID <= 0 {
		return false
	}
	c, err := s.GetCollection(ctx, userID, r.CollectionID)
	return err == nil && c.Access.Level >= 1
}

func (s *Store) canWriteRaindrop(ctx context.Context, userID int64, r *domain.Raindrop) bool {
	if r.User.ID == userID {
		return true
	}
	if r.CollectionID <= 0 {
		return false
	}
	c, err := s.GetCollection(ctx, userID, r.CollectionID)
	return err == nil && c.Access.Level >= 3
}

func (s *Store) descendantIDs(ctx context.Context, id int64) []int64 {
	rows, err := s.DB.Query(ctx, `WITH RECURSIVE tree AS (
		SELECT id FROM collections WHERE id=$1
		UNION ALL SELECT c.id FROM collections c JOIN tree t ON c.parent_id=t.id
	) SELECT id FROM tree`, id)
	if err != nil {
		return []int64{id}
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var cid int64
		_ = rows.Scan(&cid)
		out = append(out, cid)
	}
	if len(out) == 0 {
		return []int64{id}
	}
	return out
}

func scanRaindrop(row pgx.Row) (*domain.Raindrop, error) {
	var r domain.Raindrop
	var trashed *int64
	var cover *string
	var media, fileJSON []byte
	var duplicate *int64
	var cacheStatus *string
	var cacheSize *int64
	var cacheCreated *time.Time
	var reminder *time.Time
	var created, updated, deleted *time.Time
	var creatorName string
	err := row.Scan(&r.ID, &r.User.ID, &r.CreatorID, &r.CollectionID, &trashed,
		&r.Title, &r.Excerpt, &r.Note, &r.Link, &r.Canonical, &r.DuplicateKey, &r.Domain,
		&r.Type, &cover, &media, &r.Important, &r.Broken, &r.Removed, &duplicate,
		&cacheStatus, &cacheSize, &cacheCreated, &fileJSON, &r.Order, &reminder,
		&created, &updated, &creatorName, &deleted)
	if err != nil {
		return nil, err
	}
	if trashed != nil {
		r.TrashedFrom = *trashed
	}
	_ = deleted
	if cover != nil {
		r.Cover = *cover
	}
	if len(media) > 0 {
		_ = json.Unmarshal(media, &r.Media)
	}
	if r.Media == nil {
		r.Media = []domain.Media{}
	}
	if duplicate != nil {
		r.Duplicate = duplicate
	}
	if cacheStatus != nil {
		r.Cache = &domain.Cache{Status: *cacheStatus, Size: ptrInt64(cacheSize)}
		if cacheCreated != nil {
			t := domain.NewTime(*cacheCreated)
			r.Cache.Created = &t
		}
	}
	if len(fileJSON) > 0 {
		var f domain.File
		if json.Unmarshal(fileJSON, &f) == nil && f.Name != "" {
			r.File = &f
		}
	}
	if reminder != nil {
		t := domain.NewTime(*reminder)
		r.Reminder = &domain.Reminder{Date: &t}
	}
	r.Created = domain.NewTime(*created)
	r.LastUpdate = domain.NewTime(*updated)
	r.Collection = domain.Ref{ID: r.CollectionID}
	if creatorName != "" && r.CreatorID != 0 && r.CreatorID != r.User.ID {
		r.CreatorRef = &domain.CreatorRef{ID: r.CreatorID, FullName: creatorName}
	}
	if r.Highlights == nil {
		r.Highlights = []domain.Highlight{}
	}
	return &r, nil
}
