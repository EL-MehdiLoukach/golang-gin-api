// MongoDB initialization script
// This script runs when the MongoDB container starts for the first time

// Switch to the application database
db = db.getSiblingDB('golang_gin_api');

// Create collections with validation schemas
db.createCollection('users', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['username', 'email', 'password_hash', 'role', 'created_at'],
      properties: {
        username: {
          bsonType: 'string',
          minLength: 3,
          maxLength: 50,
          description: 'Username must be a string between 3-50 characters'
        },
        email: {
          bsonType: 'string',
          pattern: '^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$',
          description: 'Email must be a valid email address'
        },
        password_hash: {
          bsonType: 'string',
          minLength: 6,
          description: 'Password hash must be a string with minimum 6 characters'
        },
        first_name: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 50,
          description: 'First name must be a string between 1-50 characters'
        },
        last_name: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 50,
          description: 'Last name must be a string between 1-50 characters'
        },
        role: {
          bsonType: 'string',
          enum: ['admin', 'user'],
          description: 'Role must be either admin or user'
        },
        is_active: {
          bsonType: 'bool',
          description: 'Is active must be a boolean'
        },
        api_key: {
          bsonType: 'string',
          description: 'API key must be a string'
        },
        created_at: {
          bsonType: 'date',
          description: 'Created at must be a date'
        },
        updated_at: {
          bsonType: 'date',
          description: 'Updated at must be a date'
        }
      }
    }
  }
});

db.createCollection('products', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['name', 'sku', 'price', 'category', 'brand', 'stock', 'created_at'],
      properties: {
        name: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 200,
          description: 'Product name must be a string between 1-200 characters'
        },
        description: {
          bsonType: 'string',
          maxLength: 1000,
          description: 'Description must be a string with maximum 1000 characters'
        },
        sku: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 50,
          description: 'SKU must be a string between 1-50 characters'
        },
        price: {
          bsonType: 'double',
          minimum: 0,
          description: 'Price must be a positive number'
        },
        category: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 100,
          description: 'Category must be a string between 1-100 characters'
        },
        brand: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 100,
          description: 'Brand must be a string between 1-100 characters'
        },
        stock: {
          bsonType: 'int',
          minimum: 0,
          description: 'Stock must be a non-negative integer'
        },
        is_active: {
          bsonType: 'bool',
          description: 'Is active must be a boolean'
        },
        images: {
          bsonType: 'array',
          items: {
            bsonType: 'string'
          },
          description: 'Images must be an array of strings'
        },
        tags: {
          bsonType: 'array',
          items: {
            bsonType: 'string'
          },
          description: 'Tags must be an array of strings'
        },
        created_at: {
          bsonType: 'date',
          description: 'Created at must be a date'
        },
        updated_at: {
          bsonType: 'date',
          description: 'Updated at must be a date'
        }
      }
    }
  }
});

db.createCollection('orders', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['order_number', 'user_id', 'items', 'total_amount', 'status', 'created_at'],
      properties: {
        order_number: {
          bsonType: 'string',
          description: 'Order number must be a string'
        },
        user_id: {
          bsonType: 'objectId',
          description: 'User ID must be an ObjectId'
        },
        items: {
          bsonType: 'array',
          minItems: 1,
          items: {
            bsonType: 'object',
            required: ['product_id', 'name', 'sku', 'price', 'quantity', 'total'],
            properties: {
              product_id: {
                bsonType: 'objectId',
                description: 'Product ID must be an ObjectId'
              },
              name: {
                bsonType: 'string',
                description: 'Product name must be a string'
              },
              sku: {
                bsonType: 'string',
                description: 'SKU must be a string'
              },
              price: {
                bsonType: 'double',
                minimum: 0,
                description: 'Price must be a positive number'
              },
              quantity: {
                bsonType: 'int',
                minimum: 1,
                description: 'Quantity must be a positive integer'
              },
              total: {
                bsonType: 'double',
                minimum: 0,
                description: 'Total must be a positive number'
              }
            }
          },
          description: 'Items must be an array of order items'
        },
        total_amount: {
          bsonType: 'double',
          minimum: 0,
          description: 'Total amount must be a positive number'
        },
        status: {
          bsonType: 'string',
          enum: ['pending', 'confirmed', 'processing', 'shipped', 'delivered', 'cancelled'],
          description: 'Status must be one of the predefined values'
        },
        created_at: {
          bsonType: 'date',
          description: 'Created at must be a date'
        },
        updated_at: {
          bsonType: 'date',
          description: 'Updated at must be a date'
        }
      }
    }
  }
});

// Create indexes for better performance
db.users.createIndex({ email: 1 }, { unique: true });
db.users.createIndex({ username: 1 }, { unique: true });
db.users.createIndex({ api_key: 1 }, { unique: true, sparse: true });
db.users.createIndex({ created_at: -1 });

db.products.createIndex({ sku: 1 }, { unique: true });
db.products.createIndex({ name: 'text', description: 'text' });
db.products.createIndex({ category: 1 });
db.products.createIndex({ brand: 1 });
db.products.createIndex({ is_active: 1 });
db.products.createIndex({ created_at: -1 });

db.orders.createIndex({ order_number: 1 }, { unique: true });
db.orders.createIndex({ user_id: 1 });
db.orders.createIndex({ status: 1 });
db.orders.createIndex({ created_at: -1 });

// Insert sample data
print('Creating sample admin user...');
db.users.insertOne({
  username: 'admin',
  email: 'admin@example.com',
  password_hash: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RBSh6.1u.', // password: admin123
  first_name: 'Admin',
  last_name: 'User',
  role: 'admin',
  is_active: true,
  api_key: 'admin-api-key-12345',
  created_at: new Date(),
  updated_at: new Date()
});

print('Creating sample regular user...');
db.users.insertOne({
  username: 'testuser',
  email: 'test@example.com',
  password_hash: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RBSh6.1u.', // password: password123
  first_name: 'Test',
  last_name: 'User',
  role: 'user',
  is_active: true,
  api_key: 'user-api-key-67890',
  created_at: new Date(),
  updated_at: new Date()
});

print('Creating sample products...');
db.products.insertMany([
  {
    name: 'Laptop Pro 15"',
    description: 'High-performance laptop with 15-inch display, perfect for professionals and developers.',
    sku: 'LAPTOP-PRO-15',
    price: 1299.99,
    category: 'Electronics',
    brand: 'TechBrand',
    stock: 50,
    is_active: true,
    images: ['laptop-pro-15-1.jpg', 'laptop-pro-15-2.jpg'],
    tags: ['laptop', 'computer', 'professional', 'high-performance'],
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'Wireless Mouse',
    description: 'Ergonomic wireless mouse with precision tracking and long battery life.',
    sku: 'MOUSE-WIRELESS-001',
    price: 29.99,
    category: 'Electronics',
    brand: 'TechBrand',
    stock: 200,
    is_active: true,
    images: ['wireless-mouse-1.jpg'],
    tags: ['mouse', 'wireless', 'ergonomic', 'computer'],
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'Coffee Mug',
    description: 'Ceramic coffee mug with company logo, perfect for your morning coffee.',
    sku: 'MUG-COFFEE-001',
    price: 12.99,
    category: 'Office Supplies',
    brand: 'OfficeBrand',
    stock: 100,
    is_active: true,
    images: ['coffee-mug-1.jpg'],
    tags: ['mug', 'coffee', 'ceramic', 'office'],
    created_at: new Date(),
    updated_at: new Date()
  }
]);

print('MongoDB initialization completed successfully!');
print('Sample users created:');
print('  Admin: admin@example.com / admin123');
print('  User: test@example.com / password123');
print('Sample products and collections created with validation schemas.');
