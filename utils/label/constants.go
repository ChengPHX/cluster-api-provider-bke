package label

// label key
const (
	// WorkerNodeHost  worker node marked label name,value is the node host
	// Used to tell the BKEMachine that this node has been bound
	WorkerNodeHost = "bke.bocloud.com/worker-node"

	// MasterNodeHost master node marked label name,value is the node host
	// same as WorkerNodeHost
	MasterNodeHost = "bke.bocloud.com/master-node"

	NodeRoleMasterLabel = "node-role.kubernetes.io/master"
	NodeRoleNodeLabel   = "node-role.kubernetes.io/node"

	// AlertLabelKey alert label key
	AlertLabelKey = "kubernetes.io/alert"
	// AlertLabelValue alert label value
	AlertLabelValue = "elastalert"

	// BareMetalLabelKey baremetal label key
	BareMetalLabelKey = "kubernetes.customized/bocloud_custom_bare_metal"

	// BeyondELBLabelKey beyond elb label key
	BeyondELBLabelKey   = "nodetype"
	BeyondELBLabelValue = "loadbalance"

	BocVersionLabelKey = "kubernetes.customized/bocloud_custom_version"

	// ScriptsLabelKey scripts label key
	ScriptsLabelKey = "bke.bocloud.com/scripts"
)
