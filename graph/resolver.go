package graph

import (
	"context"
	"regexp"
	"time"

	oa "github.com/ollama/ollama/api"
	"github.com/takanoriyanagitani/go-model2ql-ollama/graph/model"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct{ *oa.Client }

func (r *Resolver) Time2string(t time.Time) string {
	return t.Format(time.RFC3339)
}

func (r *Resolver) CompilePattern(p string) (*regexp.Regexp, error) {
	return regexp.Compile(p)
}

func (r *Resolver) ListModel(
	ctx context.Context,
	i model.ListModelInput,
) ([]*model.ListModelOutput, error) {
	res, e := r.Client.List(ctx)
	if nil != e {
		return nil, e
	}

	var models []oa.ListModelResponse = res.Models

	var compiled *regexp.Regexp

	if nil != i.NamePattern {
		compiled, e = r.CompilePattern(*i.NamePattern)
		if nil != e {
			return nil, e
		}
	}

	ret := make([]*model.ListModelOutput, 0, len(models))
	for _, m := range models {
		var selected bool = true
		if nil != compiled {
			selected = compiled.MatchString(m.Model)
		}
		if !selected {
			continue
		}

		ret = append(ret, &model.ListModelOutput{
			Model:    m.Model,
			Modified: r.Time2string(m.ModifiedAt),
			Size:     m.Size,
			Digest:   m.Digest,
		})
	}

	return ret, nil
}

func (r *Resolver) LoadModel(
	ctx context.Context,
	i model.LoadModelInput,
) (*model.LoadModelOutput, error) {
	greq := &oa.GenerateRequest{
		Model: i.Model,
	}
	ret := &model.LoadModelOutput{
		Model:   "",
		Created: "",
	}
	var cb oa.GenerateResponseFunc = func(gres oa.GenerateResponse) error {
		ret.Model = gres.Model
		ret.Created = r.Time2string(gres.CreatedAt)
		return nil
	}
	e := r.Client.Generate(ctx, greq, cb)
	return ret, e
}

func (r *Resolver) UnloadModel(
	ctx context.Context,
	i model.UnloadModelInput,
) (*model.UnloadModelOutput, error) {
	var dura oa.Duration
	greq := &oa.GenerateRequest{
		Model:     i.Model,
		KeepAlive: &dura,
	}
	ret := &model.UnloadModelOutput{
		Model:   "",
		Created: "",
	}
	var cb oa.GenerateResponseFunc = func(gres oa.GenerateResponse) error {
		ret.Model = gres.Model
		ret.Created = r.Time2string(gres.CreatedAt)
		return nil
	}
	e := r.Client.Generate(ctx, greq, cb)
	return ret, e
}

func (r *Resolver) DeleteModel(
	ctx context.Context,
	i model.DeleteModelInput,
) (*model.DeleteModelOutput, error) {
	req := &oa.DeleteRequest{
		Model: i.Model,
	}
	e := r.Client.Delete(ctx, req)

	ret := &model.DeleteModelOutput{
		Kind:    model.DeleteModelErrorKindUnspecified,
		Message: nil,
	}

	if nil != e {
		ret.Kind = model.DeleteModelErrorKindNotFound
	}

	return ret, e
}

func (r *Resolver) ListRunningModel(
	ctx context.Context,
	i model.ListRunningModelInput,
) ([]*model.ListRunningModelOutput, error) {
	res, e := r.Client.ListRunning(ctx)
	if nil != e {
		return nil, e
	}

	var models []oa.ProcessModelResponse = res.Models

	var compiled *regexp.Regexp

	if nil != i.NamePattern {
		compiled, e = r.CompilePattern(*i.NamePattern)
		if nil != e {
			return nil, e
		}
	}

	ret := make([]*model.ListRunningModelOutput, 0, len(models))
	for _, m := range models {
		var selected bool = true
		if nil != compiled {
			selected = compiled.MatchString(m.Model)
		}
		if !selected {
			continue
		}

		ret = append(ret, &model.ListRunningModelOutput{
			Model:    m.Model,
			Expires:  r.Time2string(m.ExpiresAt),
			Size:     m.Size,
			SizeVram: m.SizeVRAM,
			Digest:   m.Digest,
		})
	}

	return ret, nil
}
