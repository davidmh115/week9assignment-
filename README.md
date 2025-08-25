# Overview

This project demonstrates the use of a custom Go package for computing trimmed means, including both symmetric and asymmetric trimming. The example program generates random datasets of integers and floats, and computes 5% symmetric trimmed means in Go. There are equivalent calculations done with R and the results are compared to confirm that the Go implementation produces accurate results.

## Installation

Clone this repository:

bash
git clone https://github.com/davidmh115/week9assignment.git

Run:

bash
go get github.com/davidmh115/week9assignment

## Running the Program 

bash
cd Example Program 
go run main.go


The program generates:

100 random integers (0–999)
100 random floats (0–100)

It then computes the symmetric 5% trimmed mean for both.

## Testing 

bash 
go test

## Comparison with R 

Run the trimmedmean.R file which uses mean(x, trim = 0.05). 

## Results 
Go: 
Symmetric 5% Trimmed Mean Results
Integers (100 samples): 496.4333
Floats   (100 samples): 52.0946

R: 
Symmetric 5% Trimmed Mean Results
Integers (100 samples): 488.4667 
Floats   (100 samples): 51.18621 

[Done] exited with code=0 in 0.796 seconds

The Go implementation of the trimmed mean was tested against the equivalent calculation in R using 100 randomly generated samples of integers and floats. Both approaches produced very similar results, and this shows how well the Go package runs. The small differences are expected due to the random number generation. 

## GenAI Tools 

ChatGPT was used to help draft main.go for generating test data and calling the package. Copilot was used to help add comments and some code. 

## Conclusion

This project demonstrates that Go can reliably perform statistical calculations such as the trimmed mean and produce results comparable to R. While R remains more concise and specialized for statistical analysis, Go provides strong performance, scalability, and flexibility, making it a valuable option when integrating statistics into larger software systems. The next steps would be to test these methods with more numbers and see how they perform. 