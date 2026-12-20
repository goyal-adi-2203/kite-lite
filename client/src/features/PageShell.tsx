import type { ReactNode } from "react";
import { Box, Typography } from "@mui/material";

type PageShellProps = {
    title: string
    description?: string
    children?: ReactNode
};

export default function PageShell({
    title, description, children
}: PageShellProps) {
  return (
    <Box
      component="section"
      sx={{
        minHeight: "100%",
        bgcolor: "background.default",
        p: { xs: 2, md: 3 },
      }}
    >
        <Typography variant="h5" sx={{ fontWeight: 700, color: "text.primary" }}>{title}</Typography>
        {description && <Typography sx={{ mt: 1 }}>{description}</Typography>}
        {children}
    </Box>
  );
};
