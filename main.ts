// Main.ts - Meal Cost Calculator
const mealCost: number = 315.99;
const numPeople: number = 5;
const taxRate: number = 0.13;
const tipRate: number = 0.15;

const taxAmount: number = mealCost * taxRate;
const tipAmount: number = mealCost * tipRate;
const totalCost: number = mealCost + taxAmount + tipAmount;
const costPerPerson: number = totalCost / numPeople;

console.log("Subtotal: $" + mealCost.toFixed(2));
console.log("Tax: $" + taxAmount.toFixed(2));
console.log("Tip: $" + tipAmount.toFixed(2));
console.log("Total: $" + totalCost.toFixed(2));
console.log("Cost per person: $" + costPerPerson.toFixed(2));
