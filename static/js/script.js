const units = {
    length: ["millimeters", "centimeters", "meters", "kilometers", "inch", "feet", "yard", "mile"],
    weight: ["milligrams", "grams", "kilograms", "ounce", "pound"],
    temperature: ["celsius", "fahrenheit", "kelvin"]
}

const categorySelect = document.getElementById('category');
const fromSelect = document.getElementById('fromUnit');
const toSelect = document.getElementById('toUnit');
const resultDiv = document.getElementById('result');
const swapButton = document.getElementById('swapButton');

swapButton.addEventListener('click', () =>{
    const tempUnit = fromSelect.value;
    fromSelect.value = toSelect.value
    toSelect.value = tempUnit

    if(document.getElementById('inputValue').value !== ""){
        doConversion();
    }
});


function updateUnits(){
    const selectedCategory = categorySelect.value;
    const availableUnits = units[selectedCategory];

    fromSelect.innerHTML = '';
    toSelect.innerHTML = '';

    availableUnits.forEach(unit => {
        fromSelect.add(new Option(unit, unit));
        toSelect.add(new Option(unit, unit));
    });
}

categorySelect.addEventListener('change', updateUnits);
updateUnits();

async function doConversion(){

    const amount = parseFloat(document.getElementById('inputValue').value);

    if (isNaN(amount)){
        resultDiv.innerText = "Please enter a valid number."
        return;
    }

    resultDiv.innerText = "Calculating..."

    const requestData = {
        category : categorySelect.value,
        value : amount,
        from : fromSelect.value,
        to : toSelect.value
    };

    try {
        const response = await fetch('/convert',{
            method: 'POST',
            headers : {
                'Content-Type': 'application/json'
            },
            body : JSON.stringify(requestData)
        });

        const data = await response.json();

        if(data.error){
            resultDiv.innerText = "Error: " + data.error;
        } else {
            resultDiv.innerText = `${amount} ${fromSelect.value} = ${data.result} ${toSelect.value}`;
        }
    } catch (error){
        resultDiv.innerText = "Error connecting to the server.";
    }
}