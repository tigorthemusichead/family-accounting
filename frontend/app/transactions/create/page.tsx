"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import {
  Box,
  Container,
  Typography,
  Paper,
  TextField,
  Button,
  IconButton,
  Alert,
  Snackbar,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
} from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import AddIcon from "@mui/icons-material/Add";

interface TransactionForm {
  name: string;
  date: string;
  value: number | string;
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

export default function CreateTransactionPage() {
  const router = useRouter();

  const [formData, setFormData] = useState<TransactionForm>({
    name: "",
    date: new Date().toISOString().split("T")[0],
    value: "",
    currency: "USD",
  });

  const [errors, setErrors] = useState<{
    name?: string;
    date?: string;
    value?: string;
  }>({});

  const [isSubmitting, setIsSubmitting] = useState(false);
  const [snackbar, setSnackbar] = useState<{
    open: boolean;
    message: string;
    severity: "success" | "error";
  }>({
    open: false,
    message: "",
    severity: "success",
  });

  const validateForm = (): boolean => {
    const newErrors: { name?: string; date?: string; value?: string } = {};

    if (!formData.name.trim()) {
      newErrors.name = "Transaction name is required";
    }

    if (!formData.date) {
      newErrors.date = "Date is required";
    }

    if (formData.value === "" || formData.value === null) {
      newErrors.value = "Amount is required";
    } else if (isNaN(Number(formData.value))) {
      newErrors.value = "Amount must be a valid number";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleInputChange = (field: keyof TransactionForm, value: string | number) => {
    setFormData({
      ...formData,
      [field]: value,
    });
    // Clear error for this field when user starts typing
    if (errors[field as keyof typeof errors]) {
      setErrors({
        ...errors,
        [field]: undefined,
      });
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) {
      return;
    }

    setIsSubmitting(true);

    try {
      const token = localStorage.getItem("auth_token");

      if (!token) {
        router.push("/auth/login");
        return;
      }

      const newTransaction = {
        name: formData.name,
        date: formData.date,
        value: Number(formData.value),
        currency: formData.currency,
      };

      const response = await fetch("http://localhost:8080/api/transactions", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(newTransaction),
      });

      if (response.status === 401) {
        localStorage.removeItem("auth_token");
        router.push("/auth/login");
        return;
      }

      if (response.status === 400) {
        setSnackbar({
          open: true,
          message: "Invalid transaction data. Please check your input.",
          severity: "error",
        });
        return;
      }

      const data = await response.json();

      if (data.Success) {
        setSnackbar({
          open: true,
          message: "Transaction created successfully",
          severity: "success",
        });
        setTimeout(() => {
          router.push("/transactions");
        }, 1000);
      } else {
        throw new Error("Failed to create transaction");
      }
    } catch (error) {
      console.error("Error creating transaction:", error);
      setSnackbar({
        open: true,
        message: "Failed to create transaction",
        severity: "error",
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleSnackbarClose = () => {
    setSnackbar({ ...snackbar, open: false });
  };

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
            Create New Transaction
          </Typography>
        </Box>

        {/* Transaction Form */}
        <Paper elevation={2} sx={{ p: 3 }}>
          <Box component="form" onSubmit={handleSubmit} sx={{ display: "flex", flexDirection: "column", gap: 3 }}>
            <TextField
              fullWidth
              label="Name"
              value={formData.name}
              onChange={(e) => handleInputChange("name", e.target.value)}
              error={!!errors.name}
              helperText={errors.name}
              variant="outlined"
              required
              autoFocus
              placeholder="e.g., Grocery Shopping"
            />

            <TextField
              fullWidth
              label="Date"
              type="date"
              value={formData.date}
              onChange={(e) => handleInputChange("date", e.target.value)}
              error={!!errors.date}
              helperText={errors.date}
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
              value={formData.value}
              onChange={(e) => handleInputChange("value", e.target.value)}
              error={!!errors.value}
              helperText={errors.value || "Use negative values for expenses, positive for income"}
              variant="outlined"
              required
              placeholder="0.00"
              inputProps={{
                step: "0.01",
              }}
            />

            <FormControl fullWidth variant="outlined" required>
              <InputLabel id="currency-label">Currency</InputLabel>
              <Select
                labelId="currency-label"
                id="currency"
                value={formData.currency}
                onChange={(e) => handleInputChange("currency", e.target.value)}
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
            <Box sx={{ display: "flex", gap: 2, justifyContent: "flex-end", mt: 2 }}>
              <Button
                variant="outlined"
                onClick={() => router.push("/transactions")}
                disabled={isSubmitting}
              >
                Cancel
              </Button>
              <Button
                type="submit"
                variant="contained"
                startIcon={<AddIcon />}
                disabled={isSubmitting}
                color="primary"
              >
                {isSubmitting ? "Creating..." : "Create Transaction"}
              </Button>
            </Box>
          </Box>
        </Paper>

        {/* Info Card */}
        <Paper elevation={1} sx={{ p: 3, mt: 3, bgcolor: "info.light" }}>
          <Typography variant="subtitle2" sx={{ fontWeight: 600, mb: 1 }}>
            Quick Tips
          </Typography>
          <Typography variant="body2" component="ul" sx={{ m: 0, pl: 2 }}>
            <li>Use negative values for expenses (e.g., -50.00)</li>
            <li>Use positive values for income (e.g., 1000.00)</li>
            <li>Be descriptive with transaction names for easier tracking</li>
          </Typography>
        </Paper>
      </Box>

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
