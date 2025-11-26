"use client";

import { useState, useEffect } from "react";
import {
  Box,
  Container,
  Typography,
  Paper,
  Card,
  CardContent,
  List,
  ListItem,
  ListItemText,
  Divider,
  Chip,
  CircularProgress,
  Fab,
  Button,
} from "@mui/material";
import TrendingUpIcon from "@mui/icons-material/TrendingUp";
import TrendingDownIcon from "@mui/icons-material/TrendingDown";
import AddIcon from "@mui/icons-material/Add";
import Header from "@/compoents/layout/Header";
import Footer from "@/compoents/layout/Footer";
import {useRouter} from "next/navigation";

interface Transaction {
  id: string;
  name: string;
  date: string;
  value: number;
  currency: string;
}

export default function Home() {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(true);

  const router = useRouter();

  useEffect(() => {
    const fetchData = async () => {
      try {
        // Get auth token from localStorage
        const token = localStorage.getItem("auth_token");

        if (!token) {
          // Redirect to login if no token
          router.push("/auth/login");
          return;
        }

        const headers = {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        };

        // Fetch transactions
        const response = await fetch("http://localhost:8080/api/transactions", {
          headers,
        });

        // Check for authentication errors
        if (response.status === 401) {
          // Invalid or expired token, redirect to login
          localStorage.removeItem("auth_token");
          router.push("/auth/login");
          return;
        }

        // Parse response
        const data = await response.json();

        // Set transactions (sorted by date, newest first)
        if (data.Success && data.data) {
          const sortedTransactions = [...data.data].sort((a, b) => {
            return new Date(b.date).getTime() - new Date(a.date).getTime();
          });
          setTransactions(sortedTransactions);
        }
      } catch (error) {
        console.error("Error fetching data:", error);
        // On network error, redirect to login
        router.push("/auth/login");
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [router]);

  const formatCurrency = (value: number, currency: string) => {
    try {
      return new Intl.NumberFormat("en-US", {
        style: "currency",
        currency: currency,
      }).format(Math.abs(value));
    } catch (err) {
      return `${currency} ${Math.abs(value).toFixed(2)}`;
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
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
              <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", mb: 4 }}>
                <Typography
                  variant="h4"
                  component="h1"
                  sx={{ fontWeight: 600 }}
                >
                  Transactions
                </Typography>
                <Button
                  variant="contained"
                  startIcon={<AddIcon />}
                  onClick={() => router.push("/transactions/create")}
                  sx={{ display: { xs: "none", sm: "flex" } }}
                >
                  Add Transaction
                </Button>
              </Box>

              {/* Recent Transactions */}
              {transactions.length === 0 ? (
                <Typography color="text.secondary" sx={{ py: 3, textAlign: "center" }}>
                  No transactions found
                </Typography>
              ) : (
                <List sx={{ p: 0 }}>
                  {transactions.map((transaction, index) => (
                    <Box key={transaction.id} onClick={() => {
                      router.push(`/transactions/${transaction.id}`)
                    }}>
                      {index > 0 && <Divider />}
                      <ListItem
                        sx={{
                          px: 0,
                          py: 2,
                          display: "flex",
                          alignItems: "center",
                        }}
                      >
                        <Box
                          sx={{
                            mr: 2,
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "center",
                            width: 40,
                            height: 40,
                            borderRadius: "50%",
                            bgcolor:
                              transaction.value >= 0
                                ? "success.light"
                                : "error.light",
                          }}
                        >
                          {transaction.value >= 0 ? (
                            <TrendingUpIcon
                              sx={{ color: "success.dark", fontSize: 24 }}
                            />
                          ) : (
                            <TrendingDownIcon
                              sx={{ color: "error.dark", fontSize: 24 }}
                            />
                          )}
                        </Box>

                        <ListItemText
                          primary={
                            <Typography variant="body1" sx={{ fontWeight: 500 }}>
                              {transaction.name}
                            </Typography>
                          }
                          secondary={
                            <Typography variant="body2" color="text.secondary">
                              {formatDate(transaction.date)}
                            </Typography>
                          }
                          sx={{ flex: 1 }}
                        />

                        <Chip
                          label={formatCurrency(transaction.value, transaction.currency)}
                          color={transaction.value >= 0 ? "success" : "error"}
                          sx={{
                            fontWeight: 600,
                            minWidth: 100,
                            "& .MuiChip-label": {
                              px: 2,
                            },
                          }}
                        />
                      </ListItem>
                    </Box>
                  ))}
                </List>
              )}
            </Box>
          </Container>
      }

      {/* Floating Action Button */}
      <Fab
        color="primary"
        aria-label="add transaction"
        onClick={() => router.push("/transactions/create")}
        sx={{
          position: "fixed",
          bottom: { xs: 72, md: 24 },
          right: { xs: 16, md: 24 },
          zIndex: 1000,
        }}
      >
        <AddIcon />
      </Fab>

      <Footer/>
    </div>
  );
}

