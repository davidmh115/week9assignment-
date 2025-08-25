# Set seed for reproducibility
set.seed(123)

# 100 random integers 0-999
ints <- sample(0:999, 100, replace = TRUE)

# 100 random floats 0-100
floats <- runif(100, min = 0, max = 100)

# Symmetric trimmed mean (trim 5% from both ends)
int_trimmed_mean <- mean(ints, trim = 0.05)
float_trimmed_mean <- mean(floats, trim = 0.05)

# Display results
cat("Symmetric 5% Trimmed Mean Results\n")
cat("Integers (100 samples):", int_trimmed_mean, "\n")
cat("Floats   (100 samples):", float_trimmed_mean, "\n")
