//go:build acceptance || networking || networksegmentranges

package networksegmentranges

import (
	"context"
	"testing"

	"github.com/gophercloud/gophercloud/v2/internal/acceptance/clients"
	networking "github.com/gophercloud/gophercloud/v2/internal/acceptance/openstack/networking/v2"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/tools"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/networksegmentranges"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

func TestNetworkSegmentRangeCRUD(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	// Skip these tests if we don't have the required extension
	networking.RequireNeutronExtension(t, client, "network-segment-range")

	// Create
	nsr, err := CreateNetworkSegmentRange(t, client)
	th.AssertNoErr(t, err)
	defer DeleteNetworkSegmentRange(t, client, nsr.ID)

	// Get
	nsrGet, err := networksegmentranges.Get(context.TODO(), client, nsr.ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, nsr.ID, nsrGet.ID)
	th.AssertEquals(t, nsr.Name, nsrGet.Name)
	th.AssertEquals(t, nsr.Description, nsrGet.Description)

	// Update
	newName := tools.RandomString("UPDATED-NSR-", 8)
	newDesc := "updated description"
	updateOpts := networksegmentranges.UpdateOpts{
		Name:        &newName,
		Description: &newDesc,
	}
	nsrUpdated, err := networksegmentranges.Update(context.TODO(), client, nsr.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, newName, nsrUpdated.Name)
	th.AssertEquals(t, newDesc, nsrUpdated.Description)

	// List
	allPages, err := networksegmentranges.List(client, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	allRanges, err := networksegmentranges.ExtractNetworkSegmentRanges(allPages)
	th.AssertNoErr(t, err)
	th.AssertIntGreaterOrEqual(t, len(allRanges), 1)
	t.Logf("Found %d network segment ranges", len(allRanges))
	tools.PrintResource(t, allRanges)
}

func TestNetworkSegmentRangeList(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	// Skip these tests if we don't have the required extension
	networking.RequireNeutronExtension(t, client, "network-segment-range")

	// List all network segment ranges
	allPages, err := networksegmentranges.List(client, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	allRanges, err := networksegmentranges.ExtractNetworkSegmentRanges(allPages)
	th.AssertNoErr(t, err)

	t.Logf("Found %d network segment ranges", len(allRanges))
	tools.PrintResource(t, allRanges)
}
