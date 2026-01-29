package networksegmentranges

import (
	"context"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/tools"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/networksegmentranges"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

// CreateNetworkSegmentRange creates a network segment range for testing.
func CreateNetworkSegmentRange(t *testing.T, client *gophercloud.ServiceClient) (*networksegmentranges.NetworkSegmentRange, error) {
	name := tools.RandomString("TESTACC-NSR-", 8)
	desc := "test network segment range"
	shared := true

	opts := networksegmentranges.CreateOpts{
		Name:        name,
		Description: desc,
		Shared:      &shared,
		NetworkType: "vxlan",
		Minimum:     20000,
		Maximum:     20100,
	}

	nsr, err := networksegmentranges.Create(context.TODO(), client, opts).Extract()
	if err != nil {
		return nil, err
	}

	tools.PrintResource(t, nsr)

	th.AssertEquals(t, nsr.Name, name)
	th.AssertEquals(t, nsr.Description, desc)
	th.AssertEquals(t, nsr.NetworkType, "vxlan")
	th.AssertEquals(t, nsr.Minimum, 20000)
	th.AssertEquals(t, nsr.Maximum, 20100)

	return nsr, nil
}

// DeleteNetworkSegmentRange deletes a network segment range.
func DeleteNetworkSegmentRange(t *testing.T, client *gophercloud.ServiceClient, id string) {
	t.Logf("Attempting to delete network segment range %s", id)

	err := networksegmentranges.Delete(context.TODO(), client, id).ExtractErr()
	if err != nil {
		t.Fatalf("Failed to delete network segment range %s: %v", id, err)
	}

	t.Logf("Deleted network segment range %s", id)
}
