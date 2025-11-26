"use client";

import { useState, useEffect } from "react";
import {
  Box,
  Container,
  Typography,
  Paper,
  CircularProgress,
  List,
  ListItem,
  Divider,
  Avatar,
} from "@mui/material";
import AccountBalanceWalletIcon from "@mui/icons-material/AccountBalanceWallet";
import Header from "@/compoents/layout/Header";
import Footer from "@/compoents/layout/Footer";

interface CurrencyBalance {
  currency: string;
  value: number;
  usd_value: number;
}

interface SavingsData {
  currencies: CurrencyBalance[];
  total_usd: number;
}

const CURRENCY_LABELS: Record<string, string> = {
  USD: "US Dollar",
  EUR: "Euro",
  RUB: "Russian Ruble",
  GEL: "Georgian Lari",
  AED: "UAE Dirham",
  BTC: "Bitcoin",
  USDT: "Tether",
};

const CURRENCY_COLORS: Record<string, string> = {
  USD: "#22c55e",
  EUR: "#3b82f6",
  RUB: "#ef4444",
  GEL: "#f59e0b",
  AED: "#8b5cf6",
  BTC: "#f97316",
  USDT: "#10b981",
};

export default function SavingsPage() {
  const [savingsData, setSavingsData] = useState<SavingsData | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchData = async () => {
      try {
        // Get auth token from localStorage
        const token = localStorage.getItem("auth_token");

        if (!token) {
          // Redirect to login if no token
          window.location.href = "/auth/login";
          return;
        }

        const headers = {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        };

        // Fetch total savings
        const response = await fetch("http://localhost:8080/api/total-savings", {
          headers,
        });

        // Check for authentication errors
        if (response.status === 401) {
          // Invalid or expired token, redirect to login
          localStorage.removeItem("auth_token");
          window.location.href = "/auth/login";
          return;
        }

        // Parse response
        const data = await response.json();
        // Set savings data
        if (data.success && data.data) {
          setSavingsData(data.data);
        }
      } catch (error) {
        console.error("Error fetching savings data:", error);
        // On network error, redirect to login
        window.location.href = "/auth/login";
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  const formatCurrency = (value: number, currency: string) => {
    if (currency === "BTC") {
      return value.toFixed(8);
    }
    return new Intl.NumberFormat("en-US", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };

  const formatUSD = (value: number) => {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: "USD",
    }).format(value);
  };

  return (
    <div style={{
      height: "100vh",
      overflow: "scroll",
      position: "relative",
      padding: "56px 0"
    }}>
      <Header/>
      {
        loading
        ? <Container maxWidth="lg">
            <Box
              sx={{
                display: "flex",
                justifyContent: "center",
                alignItems: "center",
                minHeight: "calc(100vh - 120px)",
              }}
            >
              <CircularProgress />
            </Box>
          </Container>
          : <Container maxWidth="lg">
            <Box sx={{ py: 4, pb: { xs: 10, md: 4 } }}>
              <Typography
                variant="h4"
                component="h1"
                gutterBottom
                sx={{ fontWeight: 600, mb: 4 }}
              >
                Savings
              </Typography>

              {/* Total Balance Card */}
              <Paper
                elevation={3}
                sx={{
                  p: 4,
                  mb: 4,
                  background: "linear-gradient(135deg, #11998e 0%, #38ef7d 100%)",
                  color: "white",
                }}
              >
                <Box sx={{ display: "flex", alignItems: "center", mb: 2 }}>
                  <AccountBalanceWalletIcon sx={{ fontSize: 32, mr: 2 }} />
                  <Typography variant="subtitle1" sx={{ opacity: 0.95 }}>
                    Total Balance (USD)
                  </Typography>
                </Box>
                <Typography variant="h2" component="div" sx={{ fontWeight: 700 }}>
                  {formatUSD(savingsData?.total_usd ?? 0)}
                </Typography>
              </Paper>

              {/* Currency Balances List */}
              <Paper elevation={2}>
                <Box sx={{ p: 2 }}>
                  <Typography
                    variant="h6"
                    component="h2"
                    sx={{ fontWeight: 600 }}
                  >
                    Balances by Currency
                  </Typography>
                </Box>
                <List sx={{ p: 0 }}>
                  {savingsData?.currencies?.map((currencyData, index) => (
                    <Box key={currencyData.currency}>
                      {index > 0 && <Divider />}
                      <ListItem
                        sx={{
                          py: 3,
                          px: 2,
                          display: "flex",
                          flexDirection: { xs: "column", sm: "row" },
                          alignItems: { xs: "flex-start", sm: "center" },
                          gap: 2,
                        }}
                      >
                        {/* Currency Avatar and Name */}
                        <Box sx={{ display: "flex", alignItems: "center", gap: 2, minWidth: { xs: "100%", sm: 200 } }}>
                          <Avatar
                            sx={{
                              bgcolor: CURRENCY_COLORS[currencyData.currency],
                              width: 48,
                              height: 48,
                              fontWeight: 700,
                              fontSize: "1.1rem",
                            }}
                          >
                            {currencyData.currency}
                          </Avatar>
                          <Box>
                            <Typography variant="h6" sx={{ fontWeight: 600 }}>
                              {currencyData.currency}
                            </Typography>
                            <Typography variant="body2" color="text.secondary">
                              {CURRENCY_LABELS[currencyData.currency]}
                            </Typography>
                          </Box>
                        </Box>

                        {/* Amount in Currency */}
                        <Box sx={{ flex: 1, minWidth: { xs: "100%", sm: "auto" } }}>
                          <Typography variant="body2" color="text.secondary" gutterBottom>
                            Balance
                          </Typography>
                          <Typography variant="h5" sx={{ fontWeight: 600, color: "primary.main" }}>
                            {formatCurrency(currencyData.value, currencyData.currency)}
                          </Typography>
                        </Box>

                        {/* USD Equivalent */}
                        <Box sx={{ minWidth: { xs: "100%", sm: 150 }, textAlign: { xs: "left", sm: "right" } }}>
                          <Typography variant="body2" color="text.secondary" gutterBottom>
                            USD Value
                          </Typography>
                          <Typography variant="h6" sx={{ fontWeight: 600 }}>
                            {formatUSD(currencyData.usd_value)}
                          </Typography>
                        </Box>
                      </ListItem>
                    </Box>
                  ))}
                </List>
              </Paper>

              {/* Summary Stats */}
              <Paper elevation={1} sx={{ p: 3, mt: 4, bgcolor: "grey.50" }}>
                <Typography variant="subtitle2" color="text.secondary" gutterBottom>
                  Summary
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  You have savings across {savingsData?.currencies?.length} different
                  currencies with a total value of{" "}
                  <strong>{formatUSD(savingsData?.total_usd ?? 0)}</strong>
                </Typography>
              </Paper>
            </Box>
          </Container>
      }
      <Footer/>
    </div>
  );
}
