package pull

import (
	"fmt"
	"game/modules"
	"strings"
)

func getOrderPrefix(playerId string) (bool, string, error) {

	var (
		ok       bool
		dispatch bool
		prefix   string
	)

	if len(playerId) < 5 {
		return dispatch, prefix, fmt.Errorf("unknown prefix: %s", playerId)
	}

	fbENV := map[string]bool{
		"dev": true,
		"fat": true,
		"pcr": true,
		"uat": true,
		"fbt": true,
	}

	str := strings.ToLower(playerId[:3])
	_, ok = fbENV[str]
	if ok {
		return dispatch, str, nil
	}

	rules := getSupportPrefix()
	prefix, ok = rules[playerId[1:4]]
	if !ok {
		return dispatch, prefix, fmt.Errorf("unknown prefix: %s", playerId)
	}

	dispatch = true
	return dispatch, prefix, nil
}

func getSupportPrefix() map[string]string {

	var siteIds []int

	prefixes := []string{
		"dev",
		"fat",
		"pcr",
		"uat",
		"fbt",
	}

	envs := []string{
		"dev", "fat", "pcr", "uat", "fbt",
	}

	for sid := range modules.FilSites {
		siteIds = append(siteIds, sid)
	}

	for _, sid := range siteIds {

		if int64(sid) == modules.FilbetSiteId {
			continue
		}

		siteName := modules.FilSites[sid]

		for _, env := range envs {
			prefix := fmt.Sprintf("%s_%s", siteName, env)
			if env == "fbt" {
				prefix = siteName
			}
			prefixes = append(prefixes, prefix)
		}
	}

	rsp := make(map[string]string, len(prefixes))
	for index, prefix := range prefixes {
		val := fmt.Sprintf("%03d", index+1)
		rsp[val] = prefix
	}

	return rsp
}
