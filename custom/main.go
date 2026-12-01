package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path"

	"gopkg.in/yaml.v3"
)

type SwaggerSpec struct {
	Swagger             string      `yaml:"swagger" json:"swagger"`
	Info                yaml.Node   `yaml:"info" json:"info"`
	Tags                []yaml.Node `yaml:"tags" json:"tags"`
	Host                string      `yaml:"host" json:"host"`
	BasePath            string      `yaml:"basePath" json:"basePath"`
	Schemes             []string    `yaml:"schemes" json:"schemes"`
	Consumes            []string    `yaml:"consumes" json:"consumes"`
	Produces            []string    `yaml:"produces" json:"produces"`
	Paths               yaml.Node   `yaml:"paths" json:"paths"`
	Definitions         yaml.Node   `yaml:"definitions" json:"definitions"`
	SecurityDefinitions yaml.Node   `yaml:"securityDefinitions" json:"securityDefinitions"`
	Security            []yaml.Node `yaml:"security" json:"security"`
	XTagGroups          []yaml.Node `yaml:"x-tagGroups" json:"x-tagGroups"`
}

// Merge two yaml.Node structs
func mergeNodes(node1, node2 *yaml.Node) yaml.Node {
	// Create a new node to hold the merged data
	mergedNode := yaml.Node{
		Kind:    yaml.MappingNode,                           // We are merging maps
		Content: append(node1.Content[:], node2.Content...), // Append the content of node2 to node1
	}

	return mergedNode
}

func main() {
	var dir = flag.String("dir", "", "Directory that contains the spec files")
	var inputYAMLFile = flag.String("spec-custom", "spec_custom.yaml", "Custom spec file that needs to be added")

	flag.Parse()

	if dir == nil {
		panic("dir is required")
	}

	var swaggerYAMLFile = path.Join(*dir, "dynizer.swagger.yaml")
	var yamlBytes []byte

	// Load input paths
	inputPaths := &SwaggerSpec{}
	if err := loadYAML(*inputYAMLFile, &inputPaths); err != nil {
		fmt.Printf("Error loading input paths: %v\n", err)
		return
	}

	// Load or create YAML Swagger spec
	swagger := &SwaggerSpec{}
	if err := loadYAML(swaggerYAMLFile, &swagger); err != nil {
		fmt.Printf("Error loading existing YAML swagger: %v\n", err)
		return
	}

	// Merge paths
	swagger.Paths = mergeNodes(&swagger.Paths, &inputPaths.Paths)

	// Save updated swagger files
	yamlBytes, err := encodeYAML(swagger)
	if err != nil {
		fmt.Printf("Error saving YAML swagger: %v\n", err)
		return
	}

	if err := saveFile(swaggerYAMLFile, yamlBytes); err != nil {
		fmt.Printf("Error saving YAML swagger: %v\n", err)
		return
	}
}

func loadYAML(filename string, out interface{}) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, out)
}

func encodeYAML(in interface{}) ([]byte, error) {
	var buf bytes.Buffer

	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)

	err := encoder.Encode(in)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func saveFile(filename string, in []byte) error {
	return os.WriteFile(filename, in, 0644)
}
