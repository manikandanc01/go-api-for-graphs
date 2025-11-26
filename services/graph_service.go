package services

import "context"

type GraphServices struct {
}

func NewGraphServices() *GraphServices {
	return &GraphServices{}
}

func (s *GraphServices) FindAllGraphPaths(ctx context.Context, edges [][]int, start, end int) [][]int {
	graph := make(map[int][]int)

	for _, edge := range edges {
		// if _, ok := graph[edge[0]]; !ok {
			// graph[edge[0]] = make([]int, 0)
		// }
		graph[edge[0]] = append(graph[edge[0]], edge[1])
	}

	var allPaths [][]int
	var path []int
	visited := make(map[int]bool)

	var dfs func(int)

	dfs = func(node int) {
		if node == end {
			path = append(path, node)
			allPaths = append(allPaths, append([]int{}, path...))
			path = path[:len(path)-1]
			return
		}

		visited[node] = true
		path = append(path, node)
		for _, nbr := range graph[node] {
			if !visited[nbr] {
				dfs(nbr)
			}
		}

		visited[node] = false
		path = path[:len(path)-1]

	}

	dfs(start)
	return allPaths

}
