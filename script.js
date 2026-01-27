function makeVisible(divId) {
    document.getElementById(divId).style.display = "flex";
}

// Script runs after the DOM is fully loaded
document.addEventListener("DOMContentLoaded", function() {
    document.getElementById("showLocationsButton").addEventListener("click", function() {
        makeVisible("locationsDiv");
    });
    document.getElementById("showDatesButton").addEventListener("click", function() {
        makeVisible("datesDiv");
    });
     document.getElementById("geolocalizationButton").addEventListener("click", function() {
        makeVisible("datesDiv");
    });
});


// script.js - Complete Google Maps integration

// Global variables
let map = null;
let geocoder = null;
let markers = [];

// Main initialization function called by Google Maps
function initMap() {
    console.log("initMap called");
    
    // Check if we have data
    if (!window.groupieData) {
        console.error("No groupieData found!");
        showError("No concert data loaded");
        return;
    }
    
    const { artist, locations } = window.groupieData;
    console.log(`Loading map for ${artist} with ${locations.length} locations`);
    
    // Create map
    try {
        map = new google.maps.Map(document.getElementById('map'), {
            center: { lat: 48.8566, lng: 2.3522 },
            zoom: 3,
            mapTypeControl: true,
            streetViewControl: false,
            fullscreenControl: true
        });
        
        geocoder = new google.maps.Geocoder();
        
        // Load concert locations
        if (locations && locations.length > 0) {
            loadConcertLocations(locations, artist);
        } else {
            showMessage("No concert locations available");
        }
        
    } catch (error) {
        console.error("Map creation failed:", error);
        showError("Failed to create map: " + error.message);
    }
}

// Load concert locations with rate limiting
function loadConcertLocations(locations, artistName) {
    if (!locations || locations.length === 0) return;
    
    console.log(`Processing ${locations.length} locations...`);
    showMessage(`Loading ${locations.length} concert locations...`);
    
    // Clear existing markers
    clearMarkers();
    
    // Process locations with delay to avoid rate limits
    const maxToProcess = Math.min(locations.length, 8); // Limit for demo
    let processedCount = 0;
    
    const processLocation = (location, index) => {
        setTimeout(() => {
            geocodeLocation(location).then(coords => {
                if (coords) {
                    addMarker(location, coords, artistName);
                    processedCount++;
                    
                    // Zoom to fit when all are processed
                    if (processedCount === maxToProcess) {
                        setTimeout(() => zoomToAllMarkers(), 300);
                        showMessage(`Loaded ${processedCount} locations`, 2000);
                    }
                }
            }).catch(err => {
                console.warn(`Failed to geocode ${location}:`, err.message);
                processedCount++;
            });
        }, index * 400); // 400ms delay between requests
    };
    
    // Process first few locations
    for (let i = 0; i < maxToProcess; i++) {
        processLocation(locations[i], i);
    }
}

// Geocode a location name to coordinates
async function geocodeLocation(locationName) {
    return new Promise((resolve, reject) => {
        if (!geocoder) {
            reject(new Error("Geocoder not initialized"));
            return;
        }
        
        geocoder.geocode({ address: locationName }, (results, status) => {
            if (status === 'OK' && results[0]) {
                const location = results[0].geometry.location;
                resolve({
                    lat: location.lat(),
                    lng: location.lng()
                });
            } else {
                // Try fallback for known cities
                const fallback = getFallbackCoordinates(locationName);
                if (fallback) {
                    resolve(fallback);
                } else {
                    reject(new Error(`Geocoding failed: ${status}`));
                }
            }
        });
    });
}

// Fallback coordinates for common cities
function getFallbackCoordinates(locationName) {
    const cityMap = {
        "paris": { lat: 48.8566, lng: 2.3522 },
        "london": { lat: 51.5074, lng: -0.1278 },
        "new york": { lat: 40.7128, lng: -74.0060 },
        "los angeles": { lat: 34.0522, lng: -118.2437 },
        "berlin": { lat: 52.5200, lng: 13.4050 },
        "tokyo": { lat: 35.6762, lng: 139.6503 },
        "sydney": { lat: -33.8688, lng: 151.2093 },
        "rome": { lat: 41.9028, lng: 12.4964 },
        "madrid": { lat: 40.4168, lng: -3.7038 },
        "moscow": { lat: 55.7558, lng: 37.6173 }
    };
    
    const searchName = locationName.toLowerCase();
    for (const [city, coords] of Object.entries(cityMap)) {
        if (searchName.includes(city)) {
            return coords;
        }
    }
    return null;
}

// Add a marker to the map
function addMarker(locationName, coords, artistName) {
    const marker = new google.maps.Marker({
        position: coords,
        map: map,
        title: locationName,
        animation: google.maps.Animation.DROP
    });
    
    const infoWindow = new google.maps.InfoWindow({
        content: `
            <div style="padding: 10px; max-width: 200px;">
                <h4 style="margin: 0 0 5px 0; color: #4285F4;">${artistName}</h4>
                <p style="margin: 0 0 5px 0;"><strong>${locationName}</strong></p>
                <small style="color: #666;">Concert location</small>
            </div>
        `
    });
    
    marker.addListener('click', () => {
        infoWindow.open(map, marker);
    });
    
    markers.push(marker);
    return marker;
}

// Clear all markers
function clearMarkers() {
    markers.forEach(marker => marker.setMap(null));
    markers = [];
}

// Zoom to show all markers
function zoomToAllMarkers() {
    if (markers.length === 0) return;
    
    const bounds = new google.maps.LatLngBounds();
    markers.forEach(marker => bounds.extend(marker.getPosition()));
    map.fitBounds(bounds);
}

// Show a single location on map (called from HTML onclick)
function showOnMap(locationName) {
    if (!geocoder || !map) {
        alert("Map not ready yet");
        return;
    }
    
    const artistName = window.groupieData?.artist || "Artist";
    
    geocodeLocation(locationName).then(coords => {
        clearMarkers();
        addMarker(locationName, coords, artistName);
        map.setCenter(coords);
        map.setZoom(10);
    }).catch(err => {
        alert(`Could not find location: ${locationName}`);
    });
}

// Show a temporary message on the map
function showMessage(message, duration = 3000) {
    const mapDiv = document.getElementById('map');
    if (!mapDiv) return;
    
    // Remove existing message
    const existing = mapDiv.querySelector('.map-message');
    if (existing) existing.remove();
    
    // Create new message
    const msgDiv = document.createElement('div');
    msgDiv.className = 'map-message';
    msgDiv.textContent = message;
    msgDiv.style.cssText = `
        position: absolute;
        top: 10px;
        left: 50%;
        transform: translateX(-50%);
        background: rgba(0, 0, 0, 0.8);
        color: white;
        padding: 10px 20px;
        border-radius: 5px;
        z-index: 1000;
        font-family: Arial, sans-serif;
        font-size: 14px;
    `;
    
    mapDiv.appendChild(msgDiv);
    
    // Auto-remove
    if (duration > 0) {
        setTimeout(() => {
            if (msgDiv.parentNode) {
                msgDiv.style.opacity = '0';
                setTimeout(() => msgDiv.remove(), 500);
            }
        }, duration);
    }
}

// Show error message
function showError(error) {
    const mapDiv = document.getElementById('map');
    if (mapDiv) {
        mapDiv.innerHTML = `
            <div style="color: #d32f2f; padding: 40px; text-align: center;">
                <h3>Error Loading Map</h3>
                <p>${error}</p>
                <p><small>Check console for details</small></p>
            </div>
        `;
    }
    console.error("Map Error:", error);
}


function searchName() {
    var searchText = document.getElementById('searchInput').value.toLowerCase();
    var itemElements = document.querySelectorAll('a[href^="/artist?id="]');
    
    itemElements.forEach(function(itemElement) {
        var nameElement = itemElement.querySelector('h3');
        var membersElements = itemElement.querySelectorAll('.members');
        if (nameElement) {
            var itemName = nameElement.textContent.toLowerCase();
            var membersText = '';
            membersElements.forEach(function(el) {
                membersText += el.textContent.toLowerCase() + ' ';
            });
            
            if (itemName.includes(searchText) || membersText.includes(searchText)) {
                itemElement.style.display = 'block';
            } else {
                itemElement.style.display = 'none';
            }
        }
    });
}

document.addEventListener('DOMContentLoaded', function() {
    var searchInput = document.getElementById('searchInput');
    if (searchInput) {
        searchInput.addEventListener('input', searchName);
        searchInput.addEventListener('input', searchSuggestions);
    }
});

function searchSuggestions() {
    var searchText = document.getElementById('searchInput').value.toLowerCase();
    var suggestionsContainer = document.getElementById('suggestions');
    suggestionsContainer.innerHTML = ''; 
    
    if (searchText.length === 0) {
        suggestionsContainer.style.display = 'none';
        return; 
    }
    
    var itemElements = document.querySelectorAll('a[href^="/artist?id="]');
    
    itemElements.forEach(function(itemElement) {
        var nameElement = itemElement.querySelector('h3');
        var membersElements = itemElement.querySelectorAll('.members');
        if (nameElement) {
            var itemName = nameElement.textContent.toLowerCase();
            var membersText = '';
            membersElements.forEach(function(el) {
                membersText += el.textContent.toLowerCase() + ' ';
            });
            
            if (itemName.includes(searchText) || membersText.includes(searchText)) {
                var members = membersElements[0] ? membersElements[0].textContent : '';
                var firstAlbum = membersElements[1] ? membersElements[1].textContent : '';
                var creationDate = membersElements[2] ? membersElements[2].textContent : '';
                var locations = membersElements[3] ? membersElements[3].textContent : '';
                
                var suggestionItem = document.createElement('div');
                suggestionItem.className = 'suggestion-item';
                suggestionItem.innerHTML = `
                    <h3 class="suggestion-container">${nameElement.textContent}</h3>
                    <p><strong>Members:</strong> ${members}</p>
                    <p><strong>First Album:</strong> ${firstAlbum}</p>
                    <p><strong>Creation Date:</strong> ${creationDate}</p>
                    <p><strong>Locations:</strong> ${locations}</p>
                `;
                suggestionsContainer.appendChild(suggestionItem);
                suggestionItem.addEventListener('click', function() {
                    window.location.href = itemElement.href;
                });
            }
        }
    });
    
    suggestionsContainer.style.display = suggestionsContainer.children.length > 0 ? 'block' : 'none';
}

// Make functions available globally
window.initMap = initMap;
window.showOnMap = showOnMap;
window.zoomToAllMarkers = zoomToAllMarkers;
window.clearMarkers = clearMarkers;