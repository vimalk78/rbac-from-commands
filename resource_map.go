package main

type resourceInfo struct {
	Plural   string
	APIGroup string
}

var resourceMap = map[string]resourceInfo{
	// Core API group
	"pod":              {Plural: "pods", APIGroup: ""},
	"pods":             {Plural: "pods", APIGroup: ""},
	"po":               {Plural: "pods", APIGroup: ""},
	"service":          {Plural: "services", APIGroup: ""},
	"services":         {Plural: "services", APIGroup: ""},
	"svc":              {Plural: "services", APIGroup: ""},
	"secret":           {Plural: "secrets", APIGroup: ""},
	"secrets":          {Plural: "secrets", APIGroup: ""},
	"configmap":        {Plural: "configmaps", APIGroup: ""},
	"configmaps":       {Plural: "configmaps", APIGroup: ""},
	"cm":               {Plural: "configmaps", APIGroup: ""},
	"endpoint":         {Plural: "endpoints", APIGroup: ""},
	"endpoints":        {Plural: "endpoints", APIGroup: ""},
	"ep":               {Plural: "endpoints", APIGroup: ""},
	"endpointslice":    {Plural: "endpointslices", APIGroup: ""},
	"endpointslices":   {Plural: "endpointslices", APIGroup: ""},
	"event":            {Plural: "events", APIGroup: ""},
	"events":           {Plural: "events", APIGroup: ""},
	"ev":               {Plural: "events", APIGroup: ""},
	"serviceaccount":   {Plural: "serviceaccounts", APIGroup: ""},
	"serviceaccounts":  {Plural: "serviceaccounts", APIGroup: ""},
	"sa":               {Plural: "serviceaccounts", APIGroup: ""},
	"namespace":        {Plural: "namespaces", APIGroup: ""},
	"namespaces":       {Plural: "namespaces", APIGroup: ""},
	"ns":               {Plural: "namespaces", APIGroup: ""},
	"node":             {Plural: "nodes", APIGroup: ""},
	"nodes":            {Plural: "nodes", APIGroup: ""},
	"no":               {Plural: "nodes", APIGroup: ""},
	"persistentvolume":       {Plural: "persistentvolumes", APIGroup: ""},
	"persistentvolumes":      {Plural: "persistentvolumes", APIGroup: ""},
	"pv":                     {Plural: "persistentvolumes", APIGroup: ""},
	"persistentvolumeclaim":  {Plural: "persistentvolumeclaims", APIGroup: ""},
	"persistentvolumeclaims": {Plural: "persistentvolumeclaims", APIGroup: ""},
	"pvc":                    {Plural: "persistentvolumeclaims", APIGroup: ""},

	// apps
	"deployment":   {Plural: "deployments", APIGroup: "apps"},
	"deployments":  {Plural: "deployments", APIGroup: "apps"},
	"deploy":       {Plural: "deployments", APIGroup: "apps"},
	"replicaset":   {Plural: "replicasets", APIGroup: "apps"},
	"replicasets":  {Plural: "replicasets", APIGroup: "apps"},
	"rs":           {Plural: "replicasets", APIGroup: "apps"},
	"daemonset":    {Plural: "daemonsets", APIGroup: "apps"},
	"daemonsets":   {Plural: "daemonsets", APIGroup: "apps"},
	"ds":           {Plural: "daemonsets", APIGroup: "apps"},
	"statefulset":  {Plural: "statefulsets", APIGroup: "apps"},
	"statefulsets": {Plural: "statefulsets", APIGroup: "apps"},
	"sts":          {Plural: "statefulsets", APIGroup: "apps"},

	// networking.k8s.io
	"ingress":        {Plural: "ingresses", APIGroup: "networking.k8s.io"},
	"ingresses":      {Plural: "ingresses", APIGroup: "networking.k8s.io"},
	"ing":            {Plural: "ingresses", APIGroup: "networking.k8s.io"},
	"networkpolicy":  {Plural: "networkpolicies", APIGroup: "networking.k8s.io"},
	"networkpolicies": {Plural: "networkpolicies", APIGroup: "networking.k8s.io"},
	"netpol":          {Plural: "networkpolicies", APIGroup: "networking.k8s.io"},

	// route.openshift.io
	"route":  {Plural: "routes", APIGroup: "route.openshift.io"},
	"routes": {Plural: "routes", APIGroup: "route.openshift.io"},

	// rbac.authorization.k8s.io
	"role":                 {Plural: "roles", APIGroup: "rbac.authorization.k8s.io"},
	"roles":                {Plural: "roles", APIGroup: "rbac.authorization.k8s.io"},
	"rolebinding":          {Plural: "rolebindings", APIGroup: "rbac.authorization.k8s.io"},
	"rolebindings":         {Plural: "rolebindings", APIGroup: "rbac.authorization.k8s.io"},
	"clusterrole":          {Plural: "clusterroles", APIGroup: "rbac.authorization.k8s.io"},
	"clusterroles":         {Plural: "clusterroles", APIGroup: "rbac.authorization.k8s.io"},
	"clusterrolebinding":   {Plural: "clusterrolebindings", APIGroup: "rbac.authorization.k8s.io"},
	"clusterrolebindings":  {Plural: "clusterrolebindings", APIGroup: "rbac.authorization.k8s.io"},

	// autoscaling
	"horizontalpodautoscaler":  {Plural: "horizontalpodautoscalers", APIGroup: "autoscaling"},
	"horizontalpodautoscalers": {Plural: "horizontalpodautoscalers", APIGroup: "autoscaling"},
	"hpa":                      {Plural: "horizontalpodautoscalers", APIGroup: "autoscaling"},

	// batch
	"job":      {Plural: "jobs", APIGroup: "batch"},
	"jobs":     {Plural: "jobs", APIGroup: "batch"},
	"cronjob":  {Plural: "cronjobs", APIGroup: "batch"},
	"cronjobs": {Plural: "cronjobs", APIGroup: "batch"},
	"cj":       {Plural: "cronjobs", APIGroup: "batch"},
}

func resolveResource(name string) (resourceInfo, bool) {
	info, ok := resourceMap[name]
	return info, ok
}
