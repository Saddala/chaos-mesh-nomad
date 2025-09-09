import { NomadJob, NomadNode, fetchNomadJobs, fetchNomadNodes } from '@/api/nomad'
import { Box, List, ListItem, ListItemText, Typography } from '@mui/material'
import { useEffect, useState } from 'react'

const Nomad = () => {
  const [jobs, setJobs] = useState<NomadJob[]>([])
  const [nodes, setNodes] = useState<NomadNode[]>([])

  useEffect(() => {
    fetchNomadJobs().then((res) => setJobs(res.data))
    fetchNomadNodes().then((res) => setNodes(res.data))
  }, [])

  return (
    <Box sx={{ p: 6 }}>
      <Typography variant="h5" gutterBottom>
        Nomad Jobs
      </Typography>
      <List>
        {jobs.map((j) => (
          <ListItem key={j.ID} divider>
            <ListItemText primary={j.Name} secondary={j.ID} />
          </ListItem>
        ))}
      </List>
      <Typography variant="h5" gutterBottom sx={{ mt: 4 }}>
        Nomad Nodes
      </Typography>
      <List>
        {nodes.map((n) => (
          <ListItem key={n.ID} divider>
            <ListItemText primary={n.Name} secondary={n.ID} />
          </ListItem>
        ))}
      </List>
    </Box>
  )
}

export default Nomad
