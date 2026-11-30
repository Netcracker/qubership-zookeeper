package controllers

import "testing"

func TestServerDataClaim(t *testing.T) {
	tests := []struct {
		name      string
		crName    string
		claimName string
		want      bool
	}{
		{name: "server data claim", crName: "zookeeper", claimName: "pvc-zookeeper-1", want: true},
		{name: "multi digit id", crName: "zookeeper", claimName: "pvc-zookeeper-12", want: true},
		{name: "dotted cr name", crName: "zk.prod", claimName: "pvc-zk.prod-1", want: true},
		{name: "dot is not a wildcard", crName: "zk.prod", claimName: "pvc-zkXprod-1", want: false},
		{name: "snapshot claim", crName: "zookeeper", claimName: "pvc-zookeeper-snapshots", want: false},
		{name: "other cr", crName: "zookeeper", claimName: "pvc-other-1", want: false},
		{name: "extra suffix", crName: "zookeeper", claimName: "pvc-zookeeper-1-extra", want: false},
		{name: "missing id", crName: "zookeeper", claimName: "pvc-zookeeper-", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serverDataClaim(tt.crName, tt.claimName)
			if err != nil {
				t.Fatalf("serverDataClaim() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("serverDataClaim() = %v, want %v", got, tt.want)
			}
		})
	}
}
