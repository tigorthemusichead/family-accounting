"use client";

import { useState, useEffect } from "react";
import { useParams, useRouter } from "next/navigation";
import {
  Box,
  Container,
  Typography,
  Paper,
  TextField,
  Button,
  CircularProgress,
  IconButton,
  Alert,
  Snackbar,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogContentText,
  DialogActions,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  FormHelperText,
} from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import DeleteIcon from "@mui/icons-material/Delete";
import EditIcon from "@mui/icons-material/Edit";
import SaveIcon from "@mui/icons-material/Save";
import CancelIcon from "@mui/icons-material/Cancel";

interface Transaction {
  id: string;
  name: string;
  date: string;
  value: number;
  currency: string;
}

const CURRENCY_OPTIONS = [
  { value: "USD", label: "USD - US Dollar" },
  { value: "EUR", label: "EUR - Euro" },
  { value: "RUB", label: "RUB - Russian Ruble" },
  { value: "GEL", label: "GEL - Georgian Lari" },
  { value: "AED", label: "AED - UAE Dirham" },
  { value: "BTC", label: "BTC - Bitcoin" },
  { value: "USDT", label: "USDT - Tether" },
];

export default function TransactionDetailPage() {
  const params = useParams();
  const router = useRouter();
  const transactionId = params.id as string;

  const [transaction, setTransaction] = useState<Transaction | null>(null);
  const [loading, setLoading] = useState(true);
  const [isEditing, setIsEditing] = useState(false);
  const [editedTransaction, setEditedTransaction] = useState<Transaction | null>(null);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [snackbar, setSnackbar] = useState<{
    open: boolean;
    message: string;
    severity: "success" | "error";
  }>({
    open: false,
    message: "",
    severity: "success",
  });

  useEffect(() => {
    const fetchTransaction = async () => {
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

        // Fetch all transactions and find the one we need
        const response = await fetch("http://localhost:8080/api/transactions", {
          headers,
        });

        // Check for authentication errors
        if (response.status === 401) {
          localStorage.removeItem("auth_token");
          router.push("/auth/login");
          return;
        }

        const data = await response.json();

        if (data.Success && data.data) {
          // Find the transaction by ID
          const foundTransaction = data.data.find(
            (t: Transaction) => t.id === transactionId
          );

          if (foundTransaction) {
            setTransaction(foundTransaction);
            setEditedTransaction(foundTransaction);
          } else {
            setSnackbar({
              open: true,
              message: "Transaction not found",
              severity: "error",
            });
          }
        }
      } catch (error) {
        console.error("Error fetching transaction:", error);
        setSnackbar({
          open: true,
          message: "Failed to load transaction",
          severity: "error",
        });
      } finally {
        setLoading(false);
      }
    };

    fetchTransaction();
  }, [transactionId, router]);

  const handleEditClick = () => {
    setIsEditing(true);
  };

  const handleCancelEdit = () => {
    setEditedTransaction(transaction);
    setIsEditing(false);
  };

  const handleSave = async () => {
    if (!editedTransaction) return;

    try {
      const token = localStorage.getItem("auth_token");

      if (!token) {
        router.push("/auth/login");
        return;
      }

      const response = await fetch("http://localhost:8080/api/transactions", {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(editedTransaction),
      });

      if (response.status === 401) {
        localStorage.removeItem("auth_token");
        router.push("/auth/login");
        return;
      }

      const data = await response.json();

      if (data.Success) {
        setTransaction(editedTransaction);
        setIsEditing(false);
        setSnackbar({
          open: true,
          message: "Transaction updated successfully",
          severity: "success",
        });
      } else {
        throw new Error("Update failed");
      }
    } catch (error) {
      console.error("Error updating transaction:", error);
      setSnackbar({
        open: true,
        message: "Failed to update transaction",
        severity: "error",
      });
    }
  };

  const handleDeleteClick = () => {
    setDeleteDialogOpen(true);
  };

  const handleDeleteConfirm = async () => {
    try {
      const token = localStorage.getItem("auth_token");

      if (!token) {
        router.push("/auth/login");
        return;
      }

      const response = await fetch("http://localhost:8080/api/transactions", {
        method: "DELETE",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ id: transactionId }),
      });

      if (response.status === 401) {
        localStorage.removeItem("auth_token");
        router.push("/auth/login");
        return;
      }

      const data = await response.json();

      if (data.Success) {
        setSnackbar({
          open: true,
          message: "Transaction deleted successfully",
          severity: "success",
        });

        setTimeout(() => {
          router.push("/transactions");
        }, 1000);
      } else {
        throw new Error("Delete failed");
      }
    } catch (error) {
      console.error("Error deleting transaction:", error);
      setSnackbar({
        open: true,
        message: "Failed to delete transaction",
        severity: "error",
      });
    } finally {
      setDeleteDialogOpen(false);
    }
  };

  const handleDeleteCancel = () => {
    setDeleteDialogOpen(false);
  };

  const handleInputChange = (field: keyof Transaction, value: string | number) => {
    if (editedTransaction) {
      setEditedTransaction({
        ...editedTransaction,
        [field]: value,
      });
    }
  };

  const handleSnackbarClose = () => {
    setSnackbar({ ...snackbar, open: false });
  };

  if (loading) {
    return (
      <Container maxWidth="md">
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
    );
  }

  if (!transaction || !editedTransaction) {
    return (
      <Container maxWidth="md">
        <Box sx={{ py: 4 }}>
          <Alert severity="error">Transaction not found</Alert>
          <Button
            variant="outlined"
            startIcon={<ArrowBackIcon />}
            onClick={() => router.push("/transactions")}
            sx={{ mt: 2 }}
          >
            Back to Transactions
          </Button>
        </Box>
      </Container>
    );
  }

  return (
    <Container maxWidth="md">
      <Box sx={{ py: 4, pb: { xs: 10, md: 4 } }}>
        {/* Header */}
        <Box sx={{ display: "flex", alignItems: "center", mb: 3 }}>
          <IconButton
            onClick={() => router.push("/transactions")}
            sx={{ mr: 2 }}
          >
            <ArrowBackIcon />
          </IconButton>
          <Typography variant="h5" component="h1" sx={{ flexGrow: 1, fontWeight: 600 }}>
            Transaction Details
          </Typography>
          {!isEditing && (
            <>
              <IconButton
                color="primary"
                onClick={handleEditClick}
                sx={{ mr: 1 }}
              >
                <EditIcon />
              </IconButton>
              <IconButton color="error" onClick={handleDeleteClick}>
                <DeleteIcon />
              </IconButton>
            </>
          )}
        </Box>

        {/* Transaction Form */}
        <Paper elevation={2} sx={{ p: 3 }}>
          <Box component="form" sx={{ display: "flex", flexDirection: "column", gap: 3 }}>
            <TextField
              fullWidth
              label="Transaction ID"
              value={transaction.id}
              disabled
              variant="outlined"
            />

            <TextField
              fullWidth
              label="Name"
              value={editedTransaction.name}
              onChange={(e) => handleInputChange("name", e.target.value)}
              disabled={!isEditing}
              variant="outlined"
              required
            />

            <TextField
              fullWidth
              label="Date"
              type="date"
              value={editedTransaction.date}
              onChange={(e) => handleInputChange("date", e.target.value)}
              disabled={!isEditing}
              variant="outlined"
              required
              InputLabelProps={{
                shrink: true,
              }}
            />

            <TextField
              fullWidth
              label="Amount"
              type="number"
              value={editedTransaction.value}
              onChange={(e) => handleInputChange("value", parseFloat(e.target.value))}
              disabled={!isEditing}
              variant="outlined"
              required
              helperText="Use negative values for expenses, positive for income"
              inputProps={{
                step: "0.01",
              }}
            />

            <FormControl fullWidth variant="outlined" required>
              <InputLabel id="currency-label">Currency</InputLabel>
              <Select
                labelId="currency-label"
                id="currency"
                value={editedTransaction.currency}
                onChange={(e) => handleInputChange("currency", e.target.value)}
                disabled={!isEditing}
                label="Currency"
              >
                {CURRENCY_OPTIONS.map((option) => (
                  <MenuItem key={option.value} value={option.value}>
                    {option.label}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            {/* Action Buttons */}
            {isEditing && (
              <Box sx={{ display: "flex", gap: 2, justifyContent: "flex-end", mt: 2 }}>
                <Button
                  variant="outlined"
                  startIcon={<CancelIcon />}
                  onClick={handleCancelEdit}
                >
                  Cancel
                </Button>
                <Button
                  variant="contained"
                  startIcon={<SaveIcon />}
                  onClick={handleSave}
                  color="primary"
                >
                  Save Changes
                </Button>
              </Box>
            )}
          </Box>
        </Paper>

        {/* Transaction Summary */}
        {!isEditing && (
          <Paper elevation={1} sx={{ p: 3, mt: 3, bgcolor: "grey.50" }}>
            <Typography variant="subtitle2" color="text.secondary" gutterBottom>
              Summary
            </Typography>
            <Typography variant="h4" sx={{ fontWeight: 600, mb: 1 }}>
              {new Intl.NumberFormat("en-US", {
                style: "currency",
                currency: transaction.currency,
              }).format(Math.abs(transaction.value))}
            </Typography>
            <Typography
              variant="body2"
              sx={{
                color: transaction.value >= 0 ? "success.main" : "error.main",
                fontWeight: 500,
              }}
            >
              {transaction.value >= 0 ? "Income" : "Expense"}
            </Typography>
          </Paper>
        )}
      </Box>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={deleteDialogOpen}
        onClose={handleDeleteCancel}
        aria-labelledby="delete-dialog-title"
      >
        <DialogTitle id="delete-dialog-title">Delete Transaction</DialogTitle>
        <DialogContent>
          <DialogContentText>
            Are you sure you want to delete this transaction? This action cannot be undone.
          </DialogContentText>
        </DialogContent>
        <DialogActions>
          <Button onClick={handleDeleteCancel} color="primary">
            Cancel
          </Button>
          <Button onClick={handleDeleteConfirm} color="error" variant="contained">
            Delete
          </Button>
        </DialogActions>
      </Dialog>

      {/* Snackbar for notifications */}
      <Snackbar
        open={snackbar.open}
        autoHideDuration={4000}
        onClose={handleSnackbarClose}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      >
        <Alert
          onClose={handleSnackbarClose}
          severity={snackbar.severity}
          sx={{ width: "100%" }}
        >
          {snackbar.message}
        </Alert>
      </Snackbar>
    </Container>
  );
}
