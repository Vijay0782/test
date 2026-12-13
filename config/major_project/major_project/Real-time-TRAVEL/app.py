from flask import (
    Flask, render_template, request, jsonify,
    redirect, url_for, session
)
from dotenv import load_dotenv
import os
import json
import time
import random
import requests
import smtplib
from email.mime.multipart import MIMEMultipart
from email.mime.text import MIMEText
import math  # distance calculations
from datetime import datetime  # time-of-day checks

# -----------------------------
# Load ENV
# -----------------------------
load_dotenv()

# -----------------------------
# Flask App
# -----------------------------
app = Flask(__name__)
app.secret_key = os.getenv("FLASK_SECRET_KEY", "change-me")

GOOGLE_MAPS_API_KEY = os.getenv("GOOGLE_MAPS_API_KEY")
SMTP_USER = os.getenv("SMTP_USER", "sklassicstechnologies@gmail.com")
SMTP_PASS = os.getenv("SMTP_PASS", "")

# -----------------------------
# JSON File Paths
# -----------------------------
USERS_FILE = "users.json"
ADMIN_FILE = "admin.json"
DANGER_ZONES_FILE = "danger_zones.json"
OTP_EXPIRY_SECONDS = 300  # 5 minutes

pending_otps = {}  # email → {otp, expires_at, metadata...}


# ==========================================================
# JSON Helpers
# ==========================================================

def load_json(file_path, default):
    """Safely load JSON file."""
    if not os.path.exists(file_path):
        with open(file_path, "w") as f:
            json.dump(default, f)
    try:
        with open(file_path, "r") as f:
            return json.load(f)
    except Exception:
        return default


def save_json(file_path, data):
    with open(file_path, "w") as f:
        json.dump(data, f, indent=2)


# ==========================================================
# USERS
# ==========================================================
def load_users():
    return load_json(USERS_FILE, [])


def save_users(users):
    save_json(USERS_FILE, users)


def find_user(email):
    email = email.lower()
    for u in load_users():
        if u["email"].lower() == email:
            return u
    return None


# ==========================================================
# ADMINS
# ==========================================================
def load_admins():
    return load_json(ADMIN_FILE, {"admins": []})["admins"]


def is_admin(email):
    email = email.lower()
    admins = load_admins()
    return any(a["email"].lower() == email for a in admins)


# ==========================================================
# DANGER ZONES
# ==========================================================
def load_danger_zones():
    if not os.path.exists(DANGER_ZONES_FILE):
        return []
    try:
        with open(DANGER_ZONES_FILE, "r", encoding="utf-8") as f:
            return json.load(f)
    except json.JSONDecodeError:
        return []


def save_danger_zones(zones):
    with open(DANGER_ZONES_FILE, "w", encoding="utf-8") as f:
        json.dump(zones, f, indent=2)


# ==========================================================
# DISTANCE / SAFETY HELPERS
# ==========================================================
def haversine_distance_meters(lat1, lng1, lat2, lng2):
    """
    Returns distance in meters between two lat/lng points.
    """
    R = 6371000  # Earth radius in meters
    phi1 = math.radians(lat1)
    phi2 = math.radians(lat2)
    dphi = math.radians(lat2 - lat1)
    dlambda = math.radians(lng2 - lng1)

    a = math.sin(dphi / 2) ** 2 + math.cos(phi1) * math.cos(phi2) * math.sin(dlambda / 2) ** 2
    c = 2 * math.atan2(math.sqrt(a), math.sqrt(1 - a))
    return R * c


def _parse_hhmm(hhmm, default_h=0, default_m=0):
    """
    Parse 'HH:MM' into (hour, minute). Fallback to defaults if invalid.
    """
    try:
        parts = str(hhmm).split(":")
        h = int(parts[0])
        m = int(parts[1]) if len(parts) > 1 else 0
        h = max(0, min(23, h))
        m = max(0, min(59, m))
        return h, m
    except Exception:
        return default_h, default_m


def is_zone_active_at(zone, epoch_seconds=None):
    """
    Check if a danger zone is active at the given time-of-day.
    Admin can set:
      active_from: "18:00"
      active_to:   "05:00"
    If the window crosses midnight (e.g. 18:00–05:00) we treat accordingly.
    """
    if epoch_seconds is None:
        epoch_seconds = time.time()

    # Server local time (or later you can set a specific timezone)
    dt = datetime.fromtimestamp(epoch_seconds)
    now_t = dt.time()
    now_minutes = now_t.hour * 60 + now_t.minute

    active_from = zone.get("active_from", "18:00")
    active_to = zone.get("active_to", "05:00")

    from_h, from_m = _parse_hhmm(active_from, 18, 0)
    to_h, to_m = _parse_hhmm(active_to, 5, 0)

    from_min = from_h * 60 + from_m
    to_min = to_h * 60 + to_m

    # Window does NOT cross midnight (e.g. 09:00–18:00)
    if from_min <= to_min:
        return from_min <= now_minutes < to_min

    # Window crosses midnight (e.g. 18:00–05:00)
    return (now_minutes >= from_min) or (now_minutes < to_min)


def analyze_route_against_zones(route, zones, epoch_seconds=None):
    """
    Analyze a route vs active danger zones:
    - Consider only zones active at the given time (based on admin's window).
    - Look at each step's start & end location.
    - If within zone radius, mark this route as touching that zone.
    - danger_score = number of hits (simple metric).
    """
    touched_zone_ids = set()
    hits = 0

    # Only active zones for this time
    active_zones = [z for z in zones if is_zone_active_at(z, epoch_seconds)]

    if not active_zones:
        # No active zones right now -> safe
        return {
            "danger_score": 0,
            "zone_ids": []
        }

    for leg in route.get("legs", []):
        for step in leg.get("steps", []):
            start = step.get("start_location", {})
            end = step.get("end_location", {})
            s_lat, s_lng = start.get("lat"), start.get("lng")
            e_lat, e_lng = end.get("lat"), end.get("lng")

            if s_lat is None or s_lng is None or e_lat is None or e_lng is None:
                continue

            for zone in active_zones:
                z_lat = float(zone.get("lat"))
                z_lng = float(zone.get("lng"))
                radius = float(zone.get("radius_meters", 400))

                # check start & end of step
                ds = haversine_distance_meters(s_lat, s_lng, z_lat, z_lng)
                de = haversine_distance_meters(e_lat, e_lng, z_lat, z_lng)

                if ds <= radius or de <= radius:
                    zone_id = str(zone.get("id", f"{z_lat},{z_lng}"))
                    if zone_id not in touched_zone_ids:
                        touched_zone_ids.add(zone_id)
                    hits += 1

    return {
        "danger_score": hits,
        "zone_ids": list(touched_zone_ids)
    }


# ==========================================================
# EMAIL OTP
# ==========================================================
def send_email(recipient_email, otp):
    try:
        sender_email = SMTP_USER
        sender_password = SMTP_PASS

        if not sender_password:
            print(f"[DEV EMAIL] To={recipient_email} OTP={otp}")
            return

        msg = MIMEMultipart()
        msg["From"] = sender_email
        msg["To"] = recipient_email
        msg["Subject"] = "Your OTP Code"

        msg.attach(MIMEText(f"Your OTP is: {otp}. Valid for 5 minutes.", "plain"))

        with smtplib.SMTP("smtp.gmail.com", 587) as server:
            server.starttls()
            server.login(sender_email, sender_password)
            server.send_message(msg)

        print("OTP sent →", recipient_email)

    except Exception as e:
        print("Email error:", e)


def generate_otp():
    return str(random.randint(100000, 999999))


# ==========================================================
# AUTH ROUTES
# ==========================================================

@app.route("/")
def root():
    if "user_email" in session:
        if session.get("is_admin"):
            return redirect(url_for("admin_dashboard"))
        return redirect(url_for("map_view"))
    return redirect(url_for("login"))


@app.route("/login", methods=["GET", "POST"])
def login():
    if request.method == "POST":
        email = request.form.get("email", "").lower()

        # allow both users & admins
        user_exists = find_user(email) or is_admin(email)
        if not user_exists:
            return render_template("login.html", error="Email not registered.")

        otp = generate_otp()
        pending_otps[email] = {
            "otp": otp,
            "expires_at": time.time() + OTP_EXPIRY_SECONDS,
            "action": "login"
        }
        send_email(email, otp)

        return render_template("verify_otp.html", email=email, action="login")

    return render_template("login.html")


@app.route("/register", methods=["GET", "POST"])
def register():
    if request.method == "POST":
        name = request.form.get("name")
        designation = request.form.get("designation")
        email = request.form.get("email").lower()

        if find_user(email):
            return render_template("register.html", error="User already exists.")

        otp = generate_otp()
        pending_otps[email] = {
            "otp": otp,
            "expires_at": time.time() + OTP_EXPIRY_SECONDS,
            "action": "register",
            "name": name,
            "designation": designation
        }
        send_email(email, otp)

        return render_template("verify_otp.html", email=email, action="register")

    return render_template("register.html")


@app.route("/verify-otp", methods=["POST"])
def verify_otp():
    email = request.form.get("email").lower()
    otp_input = request.form.get("otp")

    entry = pending_otps.get(email)
    if not entry:
        return render_template("login.html", error="OTP expired or invalid.")

    if time.time() > entry["expires_at"]:
        return render_template("login.html", error="OTP expired.")

    if otp_input != entry["otp"]:
        return render_template(
            "verify_otp.html",
            email=email,
            action=entry["action"],
            error="Invalid OTP."
        )

    # Register user
    if entry["action"] == "register":
        users = load_users()
        users.append({
            "name": entry["name"],
            "designation": entry["designation"],
            "email": email
        })
        save_users(users)

    pending_otps.pop(email, None)
    session["user_email"] = email

    # Admin redirect
    if is_admin(email):
        session["is_admin"] = True
        return redirect(url_for("admin_dashboard"))

    session["is_admin"] = False
    return redirect(url_for("map_view"))


@app.route("/logout")
def logout():
    session.clear()
    return redirect(url_for("login"))


# ==========================================================
# USER MAP PAGE
# ==========================================================
@app.route("/map")
def map_view():
    if "user_email" not in session or session.get("is_admin"):
        return redirect(url_for("login"))

    user = find_user(session["user_email"])
    return render_template(
        "index.html",
        google_maps_api_key=GOOGLE_MAPS_API_KEY,
        user=user
    )


# ==========================================================
# ADMIN DASHBOARD
# ==========================================================
@app.route("/admin")
def admin_dashboard():
    if "user_email" not in session or not session.get("is_admin"):
        return redirect(url_for("login"))

    zones = load_danger_zones()
    return render_template(
        "danger.html",
        google_maps_api_key=GOOGLE_MAPS_API_KEY,
        danger_zones=zones
    )


# ==========================================================
# API — RETURN / ADD / DELETE danger zones
# ==========================================================

@app.route("/api/danger-zones", methods=["GET", "POST"])
def api_danger_zones():
    # GET → anyone logged in can see (or even public if you want)
    if request.method == "GET":
        return jsonify(load_danger_zones())

    # POST - admin only
    if "user_email" not in session or not session.get("is_admin"):
        return jsonify({"error": "Not authorized"}), 403

    data = request.json or {}
    zones = load_danger_zones()
    new_zone = {
        "id": str(int(time.time() * 1000)),  # simple ID
        "name": data.get("name") or "Danger zone",
        "lat": float(data["lat"]),
        "lng": float(data["lng"]),
        "radius_meters": int(data.get("radius_meters", 400)),
        # admin decides active time window
        "active_from": data.get("active_from", "18:00"),
        "active_to": data.get("active_to", "05:00"),
        "created_by": session["user_email"],
        "created_at": time.strftime("%Y-%m-%d %H:%M"),
    }
    zones.append(new_zone)
    save_danger_zones(zones)
    return jsonify(new_zone), 201


# (Optional legacy-style endpoint; kept, but uses same admin check)
@app.route("/api/add-danger-zone", methods=["POST"])
def api_add_danger_zone():
    if "user_email" not in session or not session.get("is_admin"):
        return jsonify({"error": "Unauthorized"}), 403

    data = request.json or {}
    name = data.get("name")
    lat = data.get("lat")
    lng = data.get("lng")
    radius = data.get("radius_meters", 300)

    if not name or lat is None or lng is None:
        return jsonify({"error": "Missing fields"}), 400

    zones = load_danger_zones()
    new_zone = {
        "id": str(int(time.time() * 1000)),
        "name": name,
        "lat": float(lat),
        "lng": float(lng),
        "radius_meters": int(radius),
        "active_from": data.get("active_from", "18:00"),
        "active_to": data.get("active_to", "05:00"),
        "created_by": session["user_email"],
        "created_at": time.strftime("%Y-%m-%d %H:%M"),
    }
    zones.append(new_zone)
    save_danger_zones(zones)

    return jsonify({"message": "Zone added", "zone": new_zone, "zones": zones})


@app.route("/api/danger-zones/<zone_id>", methods=["DELETE"])
def api_delete_danger_zone(zone_id):
    if "user_email" not in session or not session.get("is_admin"):
        return jsonify({"error": "Not authorized"}), 403

    zones = load_danger_zones()
    new_zones = [z for z in zones if str(z.get("id")) != str(zone_id)]
    if len(new_zones) == len(zones):
        return jsonify({"error": "Zone not found"}), 404

    save_danger_zones(new_zones)
    return jsonify({"status": "deleted", "id": zone_id})


# ==========================================================
# API — Distance Matrix (existing)
# ==========================================================
@app.route("/api/road-distance", methods=["POST"])
def road_distance():
    data = request.json

    origin = f"{data['originLat']},{data['originLng']}"
    dest = f"{data['destLat']},{data['destLng']}"

    url = "https://maps.googleapis.com/maps/api/distancematrix/json"
    params = {
        "origins": origin,
        "destinations": dest,
        "mode": "driving",
        "units": "metric",
        "key": GOOGLE_MAPS_API_KEY,
    }

    res = requests.get(url, params=params).json()
    element = res["rows"][0]["elements"][0]

    if element["status"] != "OK":
        return jsonify({"error": "Route not found"}), 400

    return jsonify({
        "distance": element["distance"]["text"],
        "duration": element["duration"]["text"]
    })


# ==========================================================
# NEW: API — Analyze a route vs danger zones
# ==========================================================
@app.route("/api/analyze-route", methods=["POST"])
def analyze_route():
    """
    Body JSON:
    {
      "origin": "Hyderabad, India" OR "lat,lng",
      "destination": "KPHB, Hyderabad" OR "lat,lng",
      "mode": "driving",          // optional
      "timestamp": 1714665600     // optional (epoch seconds or ms)
    }
    """
    data = request.json or {}
    origin = data.get("origin")
    destination = data.get("destination")
    mode = data.get("mode", "driving")

    if not origin or not destination:
        return jsonify({"error": "origin and destination are required"}), 400

    # Which time to evaluate the danger window at
    ts_raw = data.get("timestamp")
    if ts_raw is None:
        epoch_seconds = time.time()
    else:
        try:
            epoch_seconds = float(ts_raw)
            # if looks like ms, convert to seconds
            if epoch_seconds > 1e12:
                epoch_seconds /= 1000.0
        except Exception:
            epoch_seconds = time.time()

    url = "https://maps.googleapis.com/maps/api/directions/json"
    params = {
        "origin": origin,
        "destination": destination,
        "mode": mode,
        "alternatives": "true",
        "key": GOOGLE_MAPS_API_KEY,
    }

    res = requests.get(url, params=params).json()

    if res.get("status") != "OK":
        return jsonify({"error": "Directions not found", "details": res.get("status")}), 400

    zones = load_danger_zones()
    analyzed_routes = []

    for route in res.get("routes", []):
        analysis = analyze_route_against_zones(route, zones, epoch_seconds)
        legs = route.get("legs", [])
        first_leg = legs[0] if legs else {}

        analyzed_routes.append({
            "summary": route.get("summary"),
            "distance": first_leg.get("distance"),
            "duration": first_leg.get("duration"),
            "danger_score": analysis["danger_score"],
            "zone_ids": analysis["zone_ids"],
            "overview_polyline": route.get("overview_polyline", {}),
        })

    if not analyzed_routes:
        return jsonify({"error": "No routes found"}), 400

    # Prefer safer route even if distance/time is more:
    # sort by danger_score first, then duration
    analyzed_routes.sort(
        key=lambda r: (r["danger_score"], r["duration"]["value"] if r["duration"] else 0)
    )

    recommended_index = 0  # safest route after sorting

    return jsonify({
        "routes": analyzed_routes,
        "danger_zones": zones,
        "recommended_index": recommended_index,
        "evaluated_at": epoch_seconds
    })


@app.route("/danger-admin")
def danger_admin():
    if "user_email" not in session or not session.get("is_admin"):
        return redirect(url_for("login"))
    user = find_user(session["user_email"])
    return render_template(
        "danger.html",
        google_maps_api_key=GOOGLE_MAPS_API_KEY,
        user=user,
    )


# ==========================================================
# RUN FLASK
# ==========================================================
if __name__ == "__main__":
    app.run(debug=True, host="0.0.0.0", port=5001)
