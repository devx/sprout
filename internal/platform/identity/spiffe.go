package identity

import "fmt"

func SPIFFEID(trustDomain, siteID, workloadType, workloadID string) string {
	return fmt.Sprintf("spiffe://%s/site/%s/%s/%s", trustDomain, siteID, workloadType, workloadID)
}
