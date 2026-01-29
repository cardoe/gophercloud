package networksegmentranges

import (
	"context"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/pagination"
)

// ListOpts allows filtering when listing network segment ranges.
type ListOpts struct {
	// ID filters by the network segment range UUID.
	ID string `q:"id"`

	// Name filters by the network segment range name.
	Name string `q:"name"`

	// Default filters by whether the range is the default.
	Default *bool `q:"default"`

	// Shared filters by whether the range is shared.
	Shared *bool `q:"shared"`

	// ProjectID filters by the project that owns the range.
	ProjectID string `q:"project_id"`

	// NetworkType filters by the type of physical network (e.g., vlan, vxlan, gre, geneve).
	NetworkType string `q:"network_type"`

	// PhysicalNetwork filters by the name of the physical network.
	PhysicalNetwork string `q:"physical_network"`

	// Minimum filters by the minimum segmentation ID.
	Minimum int `q:"minimum"`

	// Maximum filters by the maximum segmentation ID.
	Maximum int `q:"maximum"`

	// SortDir specifies the sort direction (asc or desc).
	SortDir string `q:"sort_dir"`

	// SortKey specifies the field to sort by.
	SortKey string `q:"sort_key"`
}

type ListOptsBuilder interface {
	ToNetworkSegmentRangeListQuery() (string, error)
}

func (opts ListOpts) ToNetworkSegmentRangeListQuery() (string, error) {
	q, err := gophercloud.BuildQueryString(opts)
	if err != nil {
		return "", err
	}
	return q.String(), nil
}

// List retrieves a list of network segment ranges.
func List(c *gophercloud.ServiceClient, opts ListOptsBuilder) pagination.Pager {
	url := listURL(c)
	if opts != nil {
		query, err := opts.ToNetworkSegmentRangeListQuery()
		if err != nil {
			return pagination.Pager{Err: err}
		}
		url += query
	}
	return pagination.NewPager(c, url, func(r pagination.PageResult) pagination.Page {
		return NetworkSegmentRangePage{pagination.LinkedPageBase{PageResult: r}}
	})
}

type CreateOptsBuilder interface {
	ToNetworkSegmentRangeCreateMap() (map[string]any, error)
}

// CreateOpts represents options for creating a network segment range.
type CreateOpts struct {
	// Name is the human-readable name for the network segment range.
	Name string `json:"name,omitempty"`

	// Description is the human-readable description for the network segment range.
	Description string `json:"description,omitempty"`

	// Default indicates whether this is the default network segment range.
	Default *bool `json:"default,omitempty"`

	// Shared indicates whether this network segment range is shared across all projects.
	Shared *bool `json:"shared,omitempty"`

	// ProjectID is the project owner of the network segment range.
	ProjectID string `json:"project_id,omitempty"`

	// NetworkType is the type of physical network that this range is associated with
	// (e.g., vlan, vxlan, gre, geneve). This field is required.
	NetworkType string `json:"network_type" required:"true"`

	// PhysicalNetwork is the name of the physical network associated with this range.
	PhysicalNetwork string `json:"physical_network,omitempty"`

	// Minimum is the minimum segmentation ID in this range. This field is required.
	Minimum int `json:"minimum" required:"true"`

	// Maximum is the maximum segmentation ID in this range. This field is required.
	Maximum int `json:"maximum" required:"true"`
}

func (opts CreateOpts) ToNetworkSegmentRangeCreateMap() (map[string]any, error) {
	return gophercloud.BuildRequestBody(opts, "network_segment_range")
}

// Create creates a new network segment range.
func Create(ctx context.Context, c *gophercloud.ServiceClient, opts CreateOptsBuilder) (r CreateResult) {
	b, err := opts.ToNetworkSegmentRangeCreateMap()
	if err != nil {
		r.Err = err
		return
	}
	resp, err := c.Post(ctx, createURL(c), b, &r.Body, &gophercloud.RequestOpts{
		OkCodes: []int{201},
	})
	_, r.Header, r.Err = gophercloud.ParseResponse(resp, err)
	return
}

// Get retrieves a specific network segment range.
func Get(ctx context.Context, c *gophercloud.ServiceClient, id string) (r GetResult) {
	resp, err := c.Get(ctx, getURL(c, id), &r.Body, nil)
	_, r.Header, r.Err = gophercloud.ParseResponse(resp, err)
	return
}

type UpdateOptsBuilder interface {
	ToNetworkSegmentRangeUpdateMap() (map[string]any, error)
}

// UpdateOpts represents options for updating a network segment range.
type UpdateOpts struct {
	// Name is the human-readable name for the network segment range.
	Name *string `json:"name,omitempty"`

	// Description is the human-readable description for the network segment range.
	Description *string `json:"description,omitempty"`

	// Minimum is the minimum segmentation ID in this range.
	Minimum *int `json:"minimum,omitempty"`

	// Maximum is the maximum segmentation ID in this range.
	Maximum *int `json:"maximum,omitempty"`
}

func (opts UpdateOpts) ToNetworkSegmentRangeUpdateMap() (map[string]any, error) {
	return gophercloud.BuildRequestBody(opts, "network_segment_range")
}

// Update modifies a network segment range.
func Update(ctx context.Context, c *gophercloud.ServiceClient, id string, opts UpdateOptsBuilder) (r UpdateResult) {
	b, err := opts.ToNetworkSegmentRangeUpdateMap()
	if err != nil {
		r.Err = err
		return
	}
	resp, err := c.Put(ctx, updateURL(c, id), b, &r.Body, &gophercloud.RequestOpts{
		OkCodes: []int{200},
	})
	_, r.Header, r.Err = gophercloud.ParseResponse(resp, err)
	return
}

// Delete removes a network segment range.
func Delete(ctx context.Context, c *gophercloud.ServiceClient, id string) (r DeleteResult) {
	resp, err := c.Delete(ctx, deleteURL(c, id), nil)
	_, r.Header, r.Err = gophercloud.ParseResponse(resp, err)
	return
}
