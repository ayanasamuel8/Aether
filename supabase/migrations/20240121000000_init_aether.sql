-- Aether Project Architect - Initial Database Schema
-- Migration: 20240121000000_init_aether.sql

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Projects table
CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    prompt TEXT NOT NULL,
    graph_data JSONB DEFAULT '{"nodes": [], "edges": []}',
    tech_stack TEXT[],
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    user_id UUID NOT NULL,
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'processing', 'ready', 'error'))
);

-- Nodes table
CREATE TABLE IF NOT EXISTS nodes (
    id TEXT PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    type VARCHAR(100) NOT NULL,
    data JSONB DEFAULT '{}',
    x FLOAT NOT NULL DEFAULT 0,
    y FLOAT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Edges table
CREATE TABLE IF NOT EXISTS edges (
    id TEXT PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    target TEXT NOT NULL,
    type VARCHAR(100),
    data JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_projects_user_id ON projects(user_id);
CREATE INDEX idx_projects_created_at ON projects(created_at DESC);
CREATE INDEX idx_projects_status ON projects(status);
CREATE INDEX idx_nodes_project_id ON nodes(project_id);
CREATE INDEX idx_edges_project_id ON edges(project_id);
CREATE INDEX idx_edges_source ON edges(source);
CREATE INDEX idx_edges_target ON edges(target);

-- Enable Row Level Security (RLS)
ALTER TABLE projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE nodes ENABLE ROW LEVEL SECURITY;
ALTER TABLE edges ENABLE ROW LEVEL SECURITY;

-- RLS Policies for Projects
CREATE POLICY "Users can view their own projects"
    ON projects FOR SELECT
    USING (auth.uid() = user_id);

CREATE POLICY "Users can insert their own projects"
    ON projects FOR INSERT
    WITH CHECK (auth.uid() = user_id);

CREATE POLICY "Users can update their own projects"
    ON projects FOR UPDATE
    USING (auth.uid() = user_id);

CREATE POLICY "Users can delete their own projects"
    ON projects FOR DELETE
    USING (auth.uid() = user_id);

-- RLS Policies for Nodes (inherit from project ownership)
CREATE POLICY "Users can view nodes of their projects"
    ON nodes FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = nodes.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can insert nodes to their projects"
    ON nodes FOR INSERT
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = nodes.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can update nodes of their projects"
    ON nodes FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = nodes.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can delete nodes of their projects"
    ON nodes FOR DELETE
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = nodes.project_id
            AND projects.user_id = auth.uid()
        )
    );

-- RLS Policies for Edges (inherit from project ownership)
CREATE POLICY "Users can view edges of their projects"
    ON edges FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = edges.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can insert edges to their projects"
    ON edges FOR INSERT
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = edges.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can update edges of their projects"
    ON edges FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = edges.project_id
            AND projects.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can delete edges of their projects"
    ON edges FOR DELETE
    USING (
        EXISTS (
            SELECT 1 FROM projects
            WHERE projects.id = edges.project_id
            AND projects.user_id = auth.uid()
        )
    );

-- Trigger function for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers for updated_at
CREATE TRIGGER update_projects_updated_at
    BEFORE UPDATE ON projects
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_nodes_updated_at
    BEFORE UPDATE ON nodes
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments for documentation
COMMENT ON TABLE projects IS 'Main projects table storing user-created project architectures';
COMMENT ON TABLE nodes IS 'Graph nodes representing components/features in the project map';
COMMENT ON TABLE edges IS 'Graph edges representing relationships between nodes';
COMMENT ON COLUMN projects.status IS 'Project generation status: draft, processing, ready, error';
COMMENT ON COLUMN nodes.data IS 'Additional node metadata (labels, descriptions, etc.)';
COMMENT ON COLUMN edges.data IS 'Additional edge metadata (labels, weights, etc.)';
