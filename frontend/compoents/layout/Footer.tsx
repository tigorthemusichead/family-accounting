"use client";

import { useState, useEffect } from "react";
import { usePathname } from "next/navigation";
import {
  Box,
  BottomNavigation,
  BottomNavigationAction,
  Paper,
} from "@mui/material";
import HomeIcon from "@mui/icons-material/Home";
import ReceiptIcon from "@mui/icons-material/Receipt";
import SavingsIcon from "@mui/icons-material/Savings";

const navigationItems = [
  { label: "Home", href: "/", icon: <HomeIcon /> },
  { label: "Transactions", href: "/transactions", icon: <ReceiptIcon /> },
  { label: "Savings", href: "/savings", icon: <SavingsIcon /> },
];

export default function Footer() {
  const pathname = usePathname();
  const [value, setValue] = useState(0);

  useEffect(() => {
    const currentIndex = navigationItems.findIndex(
      (item) => item.href === pathname
    );
    if (currentIndex !== -1) {
      setValue(currentIndex);
    }
  }, [pathname]);

  const handleChange = (_event: React.SyntheticEvent, newValue: number) => {
    setValue(newValue);
  };

  return (
    <Box
      component="footer"
      sx={{
        display: { xs: "block", md: "none" },
        position: "fixed",
        bottom: 0,
        left: 0,
        right: 0,
        zIndex: 1000,
      }}
    >
      <Paper elevation={8}>
        <BottomNavigation value={value} onChange={handleChange} showLabels>
          {navigationItems.map((item, index) => (
            <BottomNavigationAction
              key={item.label}
              label={item.label}
              icon={item.icon}
              href={item.href}
              component="a"
              sx={{
                minWidth: 80,
                "&.Mui-selected": {
                  color: "primary.main",
                },
              }}
            />
          ))}
        </BottomNavigation>
      </Paper>
    </Box>
  );
}
