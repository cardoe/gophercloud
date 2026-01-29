package networksegmentranges

import (
	"time"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/pagination"
)

type commonResult struct {
	gophercloud.Result
}

// Extract interprets a network segment range result as a NetworkSegmentRange.
func (r commonResult) Extract() (*NetworkSegmentRange, error) {
	var s struct {
		NetworkSegmentRange *NetworkSegmentRange `json:"network_segment_range"`
	}
	err := r.ExtractInto(&s)
	return s.NetworkSegmentRange, err
}

// CreateResult represents the result of a create operation.
type CreateResult struct {
	commonResult
}

// GetResult represents the result of a get operation.
type GetResult struct {
	commonResult
}

// UpdateResult represents the result of an update operation.
type UpdateResult struct {
	commonResult
}

// DeleteResult represents the result of a delete operation.
type DeleteResult struct {
	gophercloud.ErrResult
}

// NetworkSegmentRange represents a network segment range.
type NetworkSegmentRange struct {
	// ID is the unique identifier for the network segment range.
	ID string `json:"id"`

	// Name is the human-readable name for the network segment range.
	Name string `json:"name"`

	// Description is the human-readable description for the network segment range.
	Description string `json:"description"`

	// Default indicates whether this is the default network segment range.
	Default bool `json:"default"`

	// Shared indicates whether this network segment range is shared across all projects.
	Shared bool `json:"shared"`

	// TenantID is the project owner of the network segment range (legacy alias for ProjectID).
	TenantID string `json:"tenant_id"`

	// ProjectID is the project owner of the network segment range.
	ProjectID string `json:"project_id"`

	// NetworkType is the type of physical network that this range is associated with
	// (e.g., vlan, vxlan, gre, geneve).
	NetworkType string `json:"network_type"`

	// PhysicalNetwork is the name of the physical network associated with this range.
	PhysicalNetwork string `json:"physical_network"`

	// Minimum is the minimum segmentation ID in this range.
	Minimum int `json:"minimum"`

	// Maximum is the maximum segmentation ID in this range.
	Maximum int `json:"maximum"`

	// Used is a mapping of segment IDs that are currently in use to the project using them.
	Used map[int]string `json:"used"`

	// Available is a list of segment IDs that are available for allocation.
	Available []int `json:"available"`

	// RevisionNumber is the revision number of the network segment range.
	RevisionNumber int `json:"revision_number"`

	// CreatedAt is the timestamp when the network segment range was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp when the network segment range was last updated.
	UpdatedAt time.Time `json:"updated_at"`

	// Tags is a list of tags associated with the network segment range.
	Tags []string `json:"tags"`
}

// NetworkSegmentRangePage is the page returned by a pager when traversing over a collection of network segment ranges.
type NetworkSegmentRangePage struct {
	pagination.LinkedPageBase
}

// IsEmpty checks whether a NetworkSegmentRangePage struct is empty.
func (r NetworkSegmentRangePage) IsEmpty() (bool, error) {
	is, err := ExtractNetworkSegmentRanges(r)
	return len(is) == 0, err
}

// ExtractNetworkSegmentRanges accepts a Page struct and extracts the elements into a slice of NetworkSegmentRange structs.
func ExtractNetworkSegmentRanges(r pagination.Page) ([]NetworkSegmentRange, error) {
	var s struct {
		NetworkSegmentRanges []NetworkSegmentRange `json:"network_segment_ranges"`
	}
	err := (r.(NetworkSegmentRangePage)).ExtractInto(&s)
	return s.NetworkSegmentRanges, err
}
