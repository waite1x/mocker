package desktop

import (
	"strings"

	"github.com/waite1x/mocker/internal/mockapi"
)

type endpointTreeNode struct {
	ID       string
	Kind     string
	Name     string
	Folder   *mockapi.Folder
	Endpoint *mockapi.TreeEndpoint
	Variant  *mockapi.TreeVariant
	Children []endpointTreeNode
}

func filterEndpointNodes(nodes []endpointTreeNode, query, method, status string) []endpointTreeNode {
	query = strings.ToLower(query)
	if query == "" && method == "all" && status == "all" {
		return nodes
	}
	var matches []endpointTreeNode
	for _, node := range nodes {
		if node.Kind == "folder" {
			matches = append(matches, filterEndpointNodes(node.Children, query, method, status)...)
			continue
		}
		e := node.Endpoint
		if node.Kind != "endpoint" || method != "all" && !strings.EqualFold(method, e.Method) || status != "all" && e.Enabled != (status == "enabled") {
			continue
		}
		if strings.Contains(strings.ToLower(e.Name+" "+e.Path), query) {
			matches = append(matches, node)
		}
	}
	return matches
}

func (n endpointTreeNode) VariantEndpointID() string {
	if n.Endpoint != nil {
		return n.Endpoint.ID
	}
	return ""
}

func buildEndpointTree(folders []mockapi.Folder, endpoints []mockapi.TreeEndpoint) []endpointTreeNode {
	folderByID := make(map[string]mockapi.Folder, len(folders))
	for _, folder := range folders {
		folderByID[folder.ID] = folder
	}
	visited := map[string]bool{}
	var buildFolder func(string) endpointTreeNode
	var buildEndpoint func(mockapi.TreeEndpoint) endpointTreeNode
	buildFolder = func(id string) endpointTreeNode {
		folder := folderByID[id]
		node := endpointTreeNode{ID: "folder:" + id, Kind: "folder", Name: folder.Name, Folder: &folder}
		if visited[id] {
			return node
		}
		visited[id] = true
		for _, child := range folders {
			if child.ParentID != nil && *child.ParentID == id {
				node.Children = append(node.Children, buildFolder(child.ID))
			}
		}
		for _, endpoint := range endpoints {
			if endpoint.FolderID != nil && *endpoint.FolderID == id {
				node.Children = append(node.Children, buildEndpoint(endpoint))
			}
			if folder.ResponseEndpointID == nil || *folder.ResponseEndpointID != endpoint.ID {
				continue
			}
			for _, variant := range endpoint.Variants {
				if variant.FolderID != nil && *variant.FolderID == id {
					variantCopy := variant
					endpointCopy := endpoint
					node.Children = append(node.Children, endpointTreeNode{
						ID: "variant:" + variant.ID, Kind: "variant", Name: variant.Name,
						Variant: &variantCopy, Endpoint: &endpointCopy,
					})
				}
			}
		}
		return node
	}
	buildEndpoint = func(endpoint mockapi.TreeEndpoint) endpointTreeNode {
		node := endpointTreeNode{ID: "endpoint:" + endpoint.ID, Kind: "endpoint", Name: endpoint.Name, Endpoint: &endpoint}
		for i := range endpoint.Variants {
			variant := endpoint.Variants[i]
			if variant.FolderID == nil {
				node.Children = append(node.Children, endpointTreeNode{ID: "variant:" + variant.ID, Kind: "variant", Name: variant.Name, Variant: &variant, Endpoint: &endpoint})
			}
		}
		for _, folder := range folders {
			if folder.ParentEndpointID != nil && *folder.ParentEndpointID == endpoint.ID {
				node.Children = append(node.Children, buildFolder(folder.ID))
			}
		}
		return node
	}
	roots := make([]endpointTreeNode, 0)
	for _, folder := range folders {
		if folder.ParentID == nil && folder.ParentEndpointID == nil {
			roots = append(roots, buildFolder(folder.ID))
		}
	}
	for _, endpoint := range endpoints {
		if endpoint.FolderID == nil || folderByID[*endpoint.FolderID].ID == "" {
			roots = append(roots, buildEndpoint(endpoint))
		}
	}
	return roots
}
